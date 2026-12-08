package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func Test_sortCityNames(t *testing.T) {
	tests := []struct {
		name string
		data map[string]*measurement
		want []string
	}{
		{
			name: "Test with multiple cities",
			data: map[string]*measurement{
				"New York":    {min: 10, max: 20, sum: 30, count: 2},
				"Los Angeles": {min: 15, max: 25, sum: 40, count: 2},
				"Chicago":     {min: 5, max: 15, sum: 20, count: 2},
			},
			want: []string{"Chicago", "Los Angeles", "New York"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sortCityNames(tt.data)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("sortCityNames() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_roundTowardPositive(t *testing.T) {
	tests := []struct {
		name  string
		sum   float64
		count int64
		want  float64
	}{
		{
			name:  "positive fractional result",
			sum:   5,
			count: 2,
			want:  3, // 2.5 -> 3
		},
		{
			name:  "negative fractional result",
			sum:   -5,
			count: 2,
			want:  -2, // -2.5 -> -2
		},
		{
			name:  "positive decimal sum",
			sum:   5.5,
			count: 2,
			want:  3, // 2.75 -> 3
		},
		{
			name:  "negative decimal sum",
			sum:   -5.5,
			count: 2,
			want:  -2, // -2.75 -> -2
		},
		{
			name:  "exact result",
			sum:   6,
			count: 2,
			want:  3,
		},
		{
			name:  "zero count",
			sum:   5,
			count: 0,
			want:  0,
		},
		{
			name:  "negative count",
			sum:   5,
			count: -2,
			want:  0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := roundTowardPositive(tt.sum, tt.count)
			if got != tt.want {
				t.Errorf("roundTowardPositive() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_parseCities(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		want    map[string]*measurement
		wantErr bool
	}{
		{
			name: "Valid input",
			data: []byte("New York;10.5\nLos Angeles;20.2\nChicago;15.8"),
			want: map[string]*measurement{
				"New York":    {min: 10.5, max: 10.5, sum: 10.5, count: 1},
				"Los Angeles": {min: 20.2, max: 20.2, sum: 20.2, count: 1},
				"Chicago":     {min: 15.8, max: 15.8, sum: 15.8, count: 1},
			},
			wantErr: false,
		},
		{
			name:    "Invalid record format",
			data:    []byte("New York;10\nLos Angeles;20;extra\nChicago;15"),
			wantErr: true,
		},
		{
			name:    "Invalid record format",
			data:    []byte("New York:10\n"),
			wantErr: true,
		},
		{
			name:    "Invalid empty record format",
			data:    []byte("\n\n\n"),
			want:    map[string]*measurement{},
			wantErr: false,
		},
		{
			name:    "Invalid temperature",
			data:    []byte("New York;abc\nLos Angeles;20\nChicago;15"),
			wantErr: true,
		},
		{
			name:    "Temperature out of range positive",
			data:    []byte("New York;101\nLos Angeles;20\nChicago;15"),
			wantErr: true,
		},
		{
			name:    "Temperature out of range negative",
			data:    []byte("New York;-101\nLos Angeles;20\nChicago;15"),
			wantErr: true,
		},
		{
			name:    "Long city name",
			data:    []byte("A very long city name that exceeds the maximum allowed length of one hundred characters______________;20\nLos Angeles;20\nChicago;15"),
			wantErr: true,
		},
		{
			name:    "Short city name",
			data:    []byte(";20\nLos Angeles;20\nChicago;15"),
			wantErr: true,
		},
		{
			name:    "Invalid record length",
			data:    []byte("New York;10;extra\nLos Angeles;20\nChicago;15"),
			wantErr: true,
		},
		{
			name:    "Empty input",
			data:    []byte(""),
			want:    map[string]*measurement{},
			wantErr: false,
		},
		{
			name: "Single city multiple entries",
			data: []byte("New York;10.5\nNew York;20.2\nNew York;15.8"),
			want: map[string]*measurement{
				"New York": {min: 10.5, max: 20.2, sum: 46.5, count: 3},
			},
			wantErr: false,
		},
		{
			name: "Multiple entries for the same city",
			data: []byte("New York;10.5\nLos Angeles;20.2\nNew York;15.8"),
			want: map[string]*measurement{
				"New York":    {min: 10.5, max: 15.8, sum: 26.3, count: 2},
				"Los Angeles": {min: 20.2, max: 20.2, sum: 20.2, count: 1},
			},
			wantErr: false,
		},
		{
			name: "Negative temperature",
			data: []byte("New York;-10.5\nLos Angeles;20.2\nChicago;15.8"),
			want: map[string]*measurement{
				"New York":    {min: -10.5, max: -10.5, sum: -10.5, count: 1},
				"Los Angeles": {min: 20.2, max: 20.2, sum: 20.2, count: 1},
				"Chicago":     {min: 15.8, max: 15.8, sum: 15.8, count: 1},
			},
			wantErr: false,
		},
		{
			name: "Temperature with decimal",
			data: []byte("New York;10.5\nLos Angeles;20.2\nChicago;15.8"),
			want: map[string]*measurement{
				"New York":    {min: 10.5, max: 10.5, sum: 10.5, count: 1},
				"Los Angeles": {min: 20.2, max: 20.2, sum: 20.2, count: 1},
				"Chicago":     {min: 15.8, max: 15.8, sum: 15.8, count: 1},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parseCities(tt.data)
			if (gotErr != nil) != tt.wantErr {
				t.Errorf("parseCities() error = %v, wantErr %v", gotErr, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseCities() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_readAndParse(t *testing.T) {

	filename := filepath.Join(t.TempDir(), "temp_weather_data.csv")
	if err := os.WriteFile(filename, []byte("New York;25.3\nLos Angeles;30.1\nChicago;24.8\n"), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		filename string
		want     map[string]*measurement
		wantErr bool
	}{
		{
			name:     "test temp file parse",
			filename: filename,
			want: map[string]*measurement{
				"New York":    {min: 25.3, max: 25.3, sum: 25.3, count: 1},
				"Los Angeles": {min: 30.1, max: 30.1, sum: 30.1, count: 1},
				"Chicago":     {min: 24.8, max: 24.8, sum: 24.8, count: 1},
			},
			wantErr: false,
		},
		{
			name:     "test non existing filemp file parse",
			filename: "non existing file name",
			want: nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := readAndParse(tt.filename)
			if (gotErr != nil) != tt.wantErr {
				t.Errorf("readAndParse() error = %v, wantErr %v", gotErr, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("readAndParse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_processRecord(t *testing.T) {
	tests := []struct {
		name        string
		city        []byte
		cities      map[string]*measurement
		temperature float64
	}{
		{
			name:        "process record for new city",
			city:        []byte("New York"),
			cities:      make(map[string]*measurement),
			temperature: 25.3,
		},
		{
			name: "process record for existing city",
			city: []byte("Madrid"),
			cities: map[string]*measurement{
				"Madrid": {min: 20.0, max: 20.0, sum: 20.0, count: 1},
			},
			temperature: 25.0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processRecord(tt.city, tt.cities, tt.temperature)
			if tt.cities[string(tt.city)] == nil {
				t.Errorf("processRecord() did not create entry for city %s", tt.city)
			}
			if tt.cities[string(tt.city)].count == 1 {
				if tt.cities[string(tt.city)].min != tt.temperature || tt.cities[string(tt.city)].max != tt.temperature || tt.cities[string(tt.city)].sum != tt.temperature {
					t.Errorf("processRecord() did not set correct values for city %s: got min=%f, max=%f, sum=%f, want min=%f, max=%f, sum=%f",
						tt.city, tt.cities[string(tt.city)].min, tt.cities[string(tt.city)].max, tt.cities[string(tt.city)].sum,
						tt.temperature, tt.temperature, tt.temperature)
				}
			}

			if tt.cities[string(tt.city)].count > 1 {
				if tt.cities[string(tt.city)].min > tt.temperature || tt.cities[string(tt.city)].max < tt.temperature {
					t.Errorf("processRecord() did not update min/max correctly for city %s: got min=%f, max=%f, new temperature=%f",
						tt.city, tt.cities[string(tt.city)].min, tt.cities[string(tt.city)].max, tt.temperature)
				}
				if tt.cities[string(tt.city)].sum != tt.cities[string(tt.city)].min+tt.cities[string(tt.city)].max {
					t.Errorf("processRecord() did not update sum correctly for city %s: got sum=%f, expected sum=%f",
						tt.city, tt.cities[string(tt.city)].sum, tt.cities[string(tt.city)].min+tt.cities[string(tt.city)].max)
				}
			}

		})
	}
}

func Test_mergeDifferentCities(t *testing.T) {
	tests := []struct {
		name        string
		destination map[string]*measurement
		source      map[string]*measurement
	}{
		{
			name:        "merge different cities",
			destination: map[string]*measurement{"Madrid": {min: 20.0, max: 20.0, sum: 20.0, count: 1}},
			source:      map[string]*measurement{"Malaga": {min: 20.0, max: 20.0, sum: 20.0, count: 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mergeCities(tt.destination, tt.source)
			if !reflect.DeepEqual(tt.destination, map[string]*measurement{"Madrid": {min: 20.0, max: 20.0, sum: 20.0, count: 1}, "Malaga": {min: 20.0, max: 20.0, sum: 20.0, count: 1}}) {
				t.Error("city merge failed, should be 2 different cities merged")
			}
		})
	}
}

func Test_mergeSimilarCities(t *testing.T) {
	tests := []struct {
		name        string
		destination map[string]*measurement
		source      map[string]*measurement
	}{
		{
			name:        "merge same cities",
			destination: map[string]*measurement{"Madrid": {min: 20.0, max: 20.0, sum: 20.0, count: 1}},
			source:      map[string]*measurement{"Madrid": {min: 18.0, max: 22.0, sum: 20.0, count: 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mergeCities(tt.destination, tt.source)
			if !reflect.DeepEqual(tt.destination, map[string]*measurement{"Madrid": {min: 18.0, max: 22.0, sum: 40.0, count: 2}}) {
				t.Error("city merge failed, should be Madrid merged")
			}
		})
	}
}

func Test_splitAtNewlines(t *testing.T) {
	tests := []struct {
		name       string
		data       []byte
		chunkCount int
		want       [][]byte
	}{
		{
			name:       "split into 2 chunks",
			data:       []byte("line1\nline2\nline3\nline4\n"),
			chunkCount: 2,
			want: [][]byte{
				[]byte("line1\nline2\nline3\n"),
				[]byte("line4\n"),
			},
		},
		{
			name:       "split small data into 2 chunks",
			data:       []byte("la"),
			chunkCount: 2,
			want: [][]byte{
				[]byte("la"),
			},
		},
		{
			name:       "split into 3 chunks",
			data:       []byte("line1\nline2\nline3\nline4\n"),
			chunkCount: 3,
			want: [][]byte{
				[]byte("line1\nline2\n"),
				[]byte("line3\n"),
				[]byte("line4\n"),
			},
		},
		{
			name:       "empty line",
			data:       []byte(""),
			chunkCount: 1,
			want: nil,
		},
		{
			name:       "split into same number as lines",
			data:       []byte("line1\nline2\nline3\nline4\n"),
			chunkCount: 4,
			want: [][]byte{
				[]byte("line1\nline2\n"),
				[]byte("line3\n"),
				[]byte("line4\n"),
			},
		},
		{
			name:       "split into more chunks than lines",
			data:       []byte("line1\nline2\nline3\nline4\n"),
			chunkCount: 5,
			want: [][]byte{
				[]byte("line1\n"),
				[]byte("line2\n"),
				[]byte("line3\n"),
				[]byte("line4\n"),
			},
		},
		{
			name:       "split into way more chunks than lines",
			data:       []byte("line1\n"),
			chunkCount: 10,
			want: [][]byte{
				[]byte("line1\n"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitAtNewlines(tt.data, tt.chunkCount)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("splitAtNewlines() = %v, want %v", got, tt.want)
			}
			if len(got) > tt.chunkCount && tt.chunkCount > 0 {
				t.Errorf("splitAtNewlines() returned more chunks than requested: got %d, want at most %d", len(got), tt.chunkCount)
			}
		})
	}
}

func Test_parseTemperature(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		want    float64
		wantErr bool
	}{
		{
			name:    "test positive temp",
			data:    []byte("10.0"),
			want:    10.0,
			wantErr: false,
		},
		{
			name:    "test positive temp",
			data:    []byte("10.4"),
			want:    10.4,
			wantErr: false,
		},
		{
			name:    "test negative temp",
			data:    []byte("-10.0"),
			want:    -10.0,
			wantErr: false,
		},
		{
			name:    "test negative temp",
			data:    []byte("-10.3"),
			want:    -10.3,
			wantErr: false,
		},
		{
			name:    "test short temp",
			data:    []byte("-1."),
			want:    0,
			wantErr: true,
		},
		{
			name:    "test invalid temp",
			data:    []byte("-a."),
			want:    0,
			wantErr: true,
		},
		{
			name:    "test invalid fractional digit temp",
			data:    []byte("-1.a"),
			want:    0,
			wantErr: true,
		},
		{
			name:    "test a lot decimal digits temp",
			data:    []byte("-1.123"),
			want:    0,
			wantErr: true,
		},
		{
			name:    "test out of range negative number temp",
			data:    []byte("-999.1"),
			want:    0,
			wantErr: true,
		},
		{
			name:    "test out of range positive number temp",
			data:    []byte("1999.1"),
			want:    0,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parseTemperature(tt.data)
			if (tt.wantErr && gotErr == nil) || (!tt.wantErr && gotErr != nil) {
				t.Errorf("parseTemperature() error = %v, wantErr %v", gotErr, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("parseTemperature() failed, wanted %v, got %v", tt.want, got)
			}
		})
	}
}
