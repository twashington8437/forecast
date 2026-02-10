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
		lat  string
		long string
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
			name:  "Should return error for invalid latitude when given invalid latitude",
			args:  args{"5e", "75"},
			want:  0,
			want1: 75,
			want2: fmt.Errorf("Latitude must be a number. Please replace value '5e' with a legitimate coordinate."),
			want3: nil,
		},
		{
			name:  "Should return error for invalid longitude when given invalid longitude",
			args:  args{"50", "6f"},
			want:  50,
			want1: 0,
			want2: nil,
			want3: fmt.Errorf("Longitude must be a number. Please replace value '6f' with a legitimate coordinate."),
		},
		{
			name:  "Should return errors for BOTH invalid latitude and longitude given invalid latitude and longitude coordinates",
			args:  args{"5e", "6k"},
			want:  0,
			want1: 0,
			want2: fmt.Errorf("Latitude must be a number. Please replace value '5e' with a legitimate coordinate."),
			want3: fmt.Errorf("Longitude must be a number. Please replace value '6k' with a legitimate coordinate."),
		},
	}

	for _, tt := range tests {
		fmt.Println(tt.name)
		t.Run(tt.name, func(t *testing.T) {
			got, got1, got2, got3 := validateCoordinates(tt.args.lat, tt.args.long)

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

	// Check the status code
	//if status := resp.StatusCode; status != http.StatusOK {
	//	t.Errorf("rr returned wrong status code: got %v want %v",
	//		status, http.StatusOK)
	//}
	//----------------------------------------------------------
	//bodyBytes, err := io.ReadAll(resp.Body)
	//if err != nil {
	//	t.Fatal(err)
	//}
	//
	//fmt.Println(string(bodyBytes))

	//if bodyString := string(bodyBytes); bodyString != expected {
	//	t.Errorf("rr returned unexpected body: got %v want %v",
	//		bodyString, expected)
	//}
	//
	//// Check headers
	//if contentType := resp.Header.Get("Content-Type"); contentType != "application/json" {
	//	t.Errorf("rr returned unexpected content type: got %v want %v",
	//		contentType, "application/json")
	//}
	//
	//
	//type args struct {
	//	w http.ResponseWriter
	//	r *http.Request
	//}
	//tests := []struct {
	//	name string
	//	args args
	//}{
	//	{
	//		name: "Should load forecast with good coordinates",
	//		args: args{w: rr, r: req},
	//	},
	//	// TODO: Add test cases.
	//}
	//for _, tt := range tests {
	//	t.Run(tt.name, func(t *testing.T) {
	//		handleForecast(tt.args.w, tt.args.r)
	//	})
	//}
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
