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

// endpoints
const (
	port               = 8080
	httpServicePattern = "/forecast/{x}/{y}"
	weatherServiceHTTP = "https://api.weather.gov/gridpoints/AKQ/%d,%d/forecast?units=us"
)

// error messages
const (
	responseErrorMessage      = "Error reading response body: %s\n\n"
	unmarshallingErrorMessage = "Error unmarshaling JSON: %s\n\n"
	requestErrorMessage       = "The HTTP request failed with error %s\n\n"
	apiErrorMessage           = "API request failed with status code: %d\n\n"
	invalidXCoordMessage      = "x coordinate must be a number ... replace value '%s' with a legitimate coordinate"
	invalidYCoordMessage      = "y coordinate must be a number ... replace value '%s' with a legitimate coordinate"
)

// front end messages
const (
	forecastMessage = "<h1>The forecast is %s with a %s temperature.</h1>"
	errorTemplate   = "<h1>%v</h1>"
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

// validateCoordinates checks the x and longitude y to see if they are legitimate numbers. If not then
// an error message is returned which is displayed to the user.
func validateCoordinates(x, y string) (int, int, error, error) {

	var xCoordErr, yCoordErr error
	xCoord, err := strconv.Atoi(x)
	if err != nil {
		xCoordErr = fmt.Errorf(invalidXCoordMessage, x)
	}

	yCoord, err := strconv.Atoi(y)
	if err != nil {
		yCoordErr = fmt.Errorf(invalidYCoordMessage, y)
	}

	return xCoord, yCoord, xCoordErr, yCoordErr
}

// handleForecast handles the GET request, processes the path parameters to retrieve data, and displays the results
func handleForecast(w http.ResponseWriter, r *http.Request) {
	xCoord, yCoord, xCoordErr, yCoordErr := validateCoordinates(r.PathValue("x"), r.PathValue("y"))

	if xCoordErr != nil || yCoordErr != nil {
		if xCoordErr != nil {
			fmt.Fprintf(w, fmt.Sprintf(errorTemplate, xCoordErr))
		}

		if yCoordErr != nil {
			fmt.Fprintf(w, fmt.Sprintf(errorTemplate, yCoordErr))
		}
		return
	}

	temp, condition, err := getNWSData(xCoord, yCoord)
	if err == nil {
		fmt.Fprintf(w, fmt.Sprintf(forecastMessage, condition, characterizeTemp(temp)))
	} else {
		fmt.Fprintf(w, fmt.Sprintf(errorTemplate, err))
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
		fmt.Printf(requestErrorMessage, err)
		return 0, "", err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		fmt.Printf(apiErrorMessage, response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Printf(responseErrorMessage, err)
		return 0, "", err
	}

	var result IPResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		fmt.Printf(unmarshallingErrorMessage, err)
		return 0, "", err
	}

	if result.Properties == nil || len(result.Properties.Periods) == 0 {
		return 0, "", errors.New("No forecast data")
	}

	return result.Properties.Periods[0].Temperature, strings.ToLower(result.Properties.Periods[0].ShortForecast), nil
}

func main() {
	router := newAppMux()

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: router,
	}

	err := server.ListenAndServe()

	if err != nil {
		fmt.Println(err)
	}
}
