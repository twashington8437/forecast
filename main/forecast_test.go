package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func Test_validateCoordinates(t *testing.T) {
	type args struct {
		x string
		y string
	}
	tests := []struct {
		name  string
		args  args
		want  int
		want1 int
		want2 error
		want3 error
	}{
		{
			name:  "Should numerical values and nil errors given legitimate coordinates",
			args:  args{"75", "50"},
			want:  75,
			want1: 50,
			want2: nil,
			want3: nil,
		},
		{
			name:  "Should return error for invalid x coordinate when given invalid x coordinate",
			args:  args{"5e", "75"},
			want:  0,
			want1: 75,
			want2: fmt.Errorf(invalidXCoordMessage, "5e"),
			want3: nil,
		},
		{
			name:  "Should return error for invalid y coordinate when given invalid y coordinate",
			args:  args{"50", "6f"},
			want:  50,
			want1: 0,
			want2: nil,
			want3: fmt.Errorf(invalidYCoordMessage, "6f"),
		},
		{
			name:  "Should return errors for BOTH invalid x and y coordinates given invalid x and y coordinates",
			args:  args{"5e", "6k"},
			want:  0,
			want1: 0,
			want2: fmt.Errorf(invalidXCoordMessage, "5e"),
			want3: fmt.Errorf(invalidYCoordMessage, "6k"),
		},
	}

	for _, tt := range tests {
		fmt.Println(tt.name)
		t.Run(tt.name, func(t *testing.T) {
			got, got1, got2, got3 := validateCoordinates(tt.args.x, tt.args.y)

			if got != tt.want {
				t.Errorf("validateCoordinates() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("validateCoordinates() got1 = %v, want %v", got1, tt.want1)
			}
			if !reflect.DeepEqual(got2, tt.want2) {
				t.Errorf("validateCoordinates() got2 = %v, want %v", got2, tt.want2)
			}
			if !reflect.DeepEqual(got3, tt.want3) {
				t.Errorf("validateCoordinates() got3 = %v, want %v", got3, tt.want3)
			}
		})
	}
}

func Test_HandleForecast(t *testing.T) {
	// Create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
	goodURL := "/forecast/50/75"

	req := httptest.NewRequest("GET", goodURL, nil)
	rr := httptest.NewRecorder()

	mux := http.NewServeMux()
	mux.HandleFunc(httpServicePattern, handleForecast)

	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("rr returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}

func Test_characterizeTemp(t *testing.T) {
	type args struct {
		temp int
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "Should return 'hot' when the temperature is above 80° F",
			args: args{temp: 96},
			want: "hot",
		},
		{
			name: "Should return 'moderate' when the temperature is above 55° F - 79° F",
			args: args{temp: 64},
			want: "moderate",
		},
		{
			name: "Should return 'cold' when the temperature is below 55° F",
			args: args{temp: 27},
			want: "cold",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := characterizeTemp(tt.args.temp); got != tt.want {
				t.Errorf("characterizeTemp() = %v, want %v", got, tt.want)
			}
		})
	}
}
