package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"sort"
	"sync"
	"syscall"
)

type measurement struct {
	min, max, sum, count int64
}

type parseResult struct {
	cities map[string]*measurement
	err    error
}

func main() {

	filename := "weather_stations1000000.csv"
	fileData, err := readAndParse(filename)
	if err != nil {
		log.Fatal(err)
	}
	cityNames := sortCityNames(fileData)

	for _, city := range cityNames {
		measurement := fileData[city]
		fmt.Printf("City: %s, Min: %.1f, Max: %.1f, Avg: %.1f\n", city, float64(measurement.min)/10, float64(measurement.max)/10, roundTowardPositive(float64(measurement.sum), measurement.count))
	}
}

func sortCityNames(data map[string]*measurement) []string {
	cityNames := make([]string, 0, len(data))
	for city := range data {
		cityNames = append(cityNames, city)
	}

	sort.Strings(cityNames)
	return cityNames
}

func readAndParse(filename string) (map[string]*measurement, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", filename, err)
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("Stat: %v", err)
	}

	size := fi.Size()
	if size <= 0 || size != int64(int(size)) {
		return nil, fmt.Errorf("Invalid file size: %d", size)
	}

	data, err := syscall.Mmap(int(f.Fd()), 0, int(size), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		log.Fatalf("Mmap: %v", err)
	}

	defer func() {
		if err := syscall.Munmap(data); err != nil {
			log.Fatalf("Munmap: %v", err)
		}
	}()

	workerCount := runtime.GOMAXPROCS(0)
	jobs := make(chan []byte, workerCount)
	results := make(chan parseResult, workerCount)

	// Pipeline:
	// producer -> jobs channel  -> workers -> results channel -> main goroutine merge

	// worker goroutines: parse chunks
	// start fixed number of workers
	var wg sync.WaitGroup
	for range workerCount {
		wg.Go(func() {
			for chunk := range jobs {
				cities, err := parseCities(chunk) // local map only
				results <- parseResult{cities: cities, err: err}
			}
		})
	}

	// producer/coordinator goroutine: send work and close results
	go func() {
		for _, chunk := range splitAtNewlines(data, workerCount) {
			jobs <- chunk
		}
		close(jobs)

		wg.Wait()
		close(results)
	}()

	cities := make(map[string]*measurement)

	for result := range results {
		if result.err != nil {
			return nil, fmt.Errorf("Error in results %v", result.err)
		}

		mergeCities(cities, result.cities)
	}

	return cities, nil
}

func splitAtNewlines(data []byte, chunkCount int) [][]byte {
	if len(data) == 0 {
		return nil
	}

	// prevents requesting more chunks than there are bytes
	if chunkCount > len(data) {
		chunkCount = len(data)
	}

	chunks := make([][]byte, 0, chunkCount)
	start := 0

	for i := 1; i < chunkCount && start < len(data); i++ {
		// Find the approximate end of chunk i by evenly dividing the file bytes.
		// For a 1,000-byte file split into 4 chunks, i=1 starts at byte 250,
		// i=2 at byte 500, and i=3 at byte 750. The code below then advances
		// this position to the next newline so no CSV record is split.
		end := len(data) * i / chunkCount
		if end < start {
			end = start
		}

		// Move forward so this chunk ends after a complete row.
		for end < len(data) && data[end] != '\n' {
			end++
		}

		if end == len(data) {
			break
		}

		end++ // Include the newline.
		chunks = append(chunks, data[start:end])
		start = end
	}

	if start < len(data) {
		chunks = append(chunks, data[start:])
	}

	return chunks
}

func mergeCities(destination, source map[string]*measurement) {
	for city, sourceEntry := range source {
		destinationEntry, exists := destination[city]
		if !exists {
			entryCopy := *sourceEntry
			destination[city] = &entryCopy
			continue
		}

		if sourceEntry.min < destinationEntry.min {
			destinationEntry.min = sourceEntry.min
		}
		if sourceEntry.max > destinationEntry.max {
			destinationEntry.max = sourceEntry.max
		}

		destinationEntry.sum += sourceEntry.sum
		destinationEntry.count += sourceEntry.count
	}
}

func parseCities(data []byte) (map[string]*measurement, error) {
	cities := make(map[string]*measurement)

	for len(data) > 0 {
		lineEnd := bytes.IndexByte(data, '\n')
		if lineEnd == -1 {
			lineEnd = len(data)
		}

		line := data[:lineEnd]
		if lineEnd < len(data) {
			data = data[lineEnd+1:]
		} else {
			data = nil
		}
		if len(line) == 0 {
			continue
		}

		before, after, ok := bytes.Cut(line, []byte{';'})
		if !ok {
			return nil, fmt.Errorf("Invalid record: %q", line)
		}

		cityBytes := before
		if len(cityBytes) < 1 || len(cityBytes) > 100 {
			return nil, fmt.Errorf("invalid city name length %d", len(cityBytes))
		}

		temperature, err := parseTemperature(after)
		if err != nil {
			return nil, fmt.Errorf("invalide temperature for %q: %w", cityBytes, err)
		}

		processRecord(cityBytes, cities, temperature)
	}

	return cities, nil
}

func parseTemperature(data []byte) (int64, error) {
	if len(data) < 3 {
		return 0, fmt.Errorf("too short temperature")
	}

	sign := 1
	if data[0] == '-' {
		sign = -1
		data = data[1:]
	}
	whole := 0
	position := 0

	for position < len(data) && data[position] != '.' {
		if data[position] < '0' || data[position] > '9' {
			return 0, fmt.Errorf("invalid digit")
		}

		whole = whole*10 + int(data[position]-'0')
		position++
	}

	if position == 0 || position+2 != len(data) || data[position] != '.' {
		return 0, fmt.Errorf("expected one decimal place")
	}

	fraction := data[position+1]
	if fraction < '0' || fraction > '9' {
		return 0, fmt.Errorf("invalid fractional digit")
	}

	tenths := sign * (whole*10 + int(fraction-'0'))
	if tenths < -999 || tenths > 999 {
		return 0, fmt.Errorf("out of range")
	}

	return int64(tenths), nil
}

func processRecord(cityBytes []byte, cities map[string]*measurement, temperature int64) {
	entry, exists := cities[string(cityBytes)]
	if !exists {
		city := string(cityBytes)

		entry = &measurement{
			min:   temperature,
			max:   temperature,
			sum:   temperature,
			count: 1,
		}
		cities[city] = entry
		return
	}

	entry.sum += temperature
	entry.count++

	if entry.count == 1 || temperature < entry.min {
		entry.min = temperature
	}
	if entry.count == 1 || temperature > entry.max {
		entry.max = temperature
	}
}

// roundTowardPositive of temperature values must be done using the semantics of IEEE 754 rounding-direction
func roundTowardPositive(sum float64, count int64) float64 {
	if count <= 0 {
		return 0
	}

	return math.Ceil(sum / float64(count))
}
