package main

import (
	"bytes"
	"log"
	"os"
	"testing"
)

var benchmarkCities map[string]*measurement

func BenchmarkReadAndParse(b *testing.B) {
	const filename = "weather_stations1000000.csv"

	data, err := os.ReadFile(filename)
	if err != nil {
		b.Fatal(err)
	}
	rows := bytes.Count(data, []byte{'\n'})
	if len(data) > 0 && data[len(data)-1] != '\n' {
		rows++
	}

	b.ReportAllocs()
	for b.Loop() {
		benchmarkCities, err = readAndParse(filename)
		if err != nil {
			log.Fatal(err)
		}
	}

	elapsed := b.Elapsed()
	totalRows := float64(rows) * float64(b.N)
	b.ReportMetric(float64(rows), "rows/op")
	b.ReportMetric(totalRows/elapsed.Seconds(), "rows/s")
	b.ReportMetric(float64(elapsed.Nanoseconds())/totalRows, "ns/row")
}

