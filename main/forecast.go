package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const (
	httpServicePattern = "/forecast/{latitude}/{longitude}"
	weatherServiceHTTP = "https://api.weather.gov/gridpoints/AKQ/%d,%d/forecast?units=us"
)

type Period struct {
	Number        int    `json:"number"`
	Name          string `json:"name"`
	ShortForecast string `json:"shortForecast"`
	Temperature   int    `json:"temperature"`
}

type Property struct {
	Periods []*Period `json:"periods"`
}

type IPResponse struct {
	Properties *Property `json:"properties"`
}

// validateCoordinates checks the latitude and longitude coordinates to see if they are legitimate numbers. If not then
// an error message is returned which is displayed to the user.
func validateCoordinates(lat, long string) (int, int, error, error) {

	var latitudeErr, longitudeErr error
	latitude, err := strconv.Atoi(lat)
	if err != nil {
		latitudeErr = fmt.Errorf("Latitude must be a number. Please replace value '%s' with a legitimate coordinate.", lat)
	}

	longitude, err := strconv.Atoi(long)
	if err != nil {
		longitudeErr = fmt.Errorf("Longitude must be a number. Please replace value '%s' with a legitimate coordinate.", long)
	}

	return latitude, longitude, latitudeErr, longitudeErr
}

// handleForecast handles the GET request, processes the path parameters to retrieve data, and displays the results
func handleForecast(w http.ResponseWriter, r *http.Request) {
	latitude, longitude, latitudeErr, longitudeErr := validateCoordinates(r.PathValue("latitude"), r.PathValue("longitude"))

	if latitudeErr != nil || longitudeErr != nil {
		if latitudeErr != nil {
			fmt.Fprintf(w, fmt.Sprintf("<h1>%v</h1>", latitudeErr))
		}

		if longitudeErr != nil {
			fmt.Fprintf(w, fmt.Sprintf("<h1>%v</h1>", longitudeErr))
		}
		return
	}

	temp, condition, err := getNWSData(latitude, longitude)
	if err == nil {
		fmt.Fprintf(w, fmt.Sprintf("<h1>The forecast is %s with a %s temperature.</h1>", condition, characterizeTemp(temp)))
	} else {
		fmt.Fprintf(w, fmt.Sprintf("<h1>%v</h1>", err))
	}
}

// characterizeTemp generalizes the temperature as hot, moderate, or cold. If the temperature is 80° F or higher, then it
// returns hot. If it is 55° F to 79° F then it returns moderate. Otherwise, it returns cold.
func characterizeTemp(temp int) string {
	if temp >= 80 {
		return "hot"
	} else if temp >= 55 {
		return "moderate"
	} else {
		return "cold"
	}
}

// newAppMux establishes the http endpoint
func newAppMux() *http.ServeMux {
	router := http.NewServeMux()
	router.HandleFunc(httpServicePattern, handleForecast)
	return router
}

// getNWSData connects to the weather API using x and y coordinates to return the forecast data for conditions and
// temperature as well as an error if there is an issue with the API endpoint or returned data.
func getNWSData(xValue, yValue int) (int, string, error) {
	url := fmt.Sprintf(weatherServiceHTTP, xValue, yValue)

	response, err := http.Get(url)
	if err != nil {
		fmt.Printf("The HTTP request failed with error %s\n\n", err)
		return 0, "", err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		fmt.Printf("API request failed with status code: %d\n\n", response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %s\n\n", err)
		return 0, "", err
	}

	var result IPResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		fmt.Printf("Error unmarshaling JSON: %s\n\n", err)
		return 0, "", err
	}

	if result.Properties == nil || len(result.Properties.Periods) == 0 {
		return 0, "", errors.New("No forecast data")
	}

	return result.Properties.Periods[0].Temperature, strings.ToLower(result.Properties.Periods[0].ShortForecast), nil
}

func main() {
	router := newAppMux()

	port := 8081
	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: router,
	}

	err := server.ListenAndServe()

	if err != nil {
		fmt.Println(err)
	}
}
