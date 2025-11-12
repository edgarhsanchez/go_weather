# Go Weather Service

A Go application using the gin-gonic library that provides weather forecasts based on latitude and longitude coordinates using the National Weather Service API.

## Features

- Accepts latitude and longitude coordinates
- Returns today's short forecast (e.g., "Partly Cloudy")
- Characterizes temperature as "hot", "cold", or "moderate"
- Uses the National Weather Service API as data source
- Supports GET requests with query parameters

## API Endpoint

### Single Weather Endpoint: `/weather`

**GET with query parameters:**
```
GET /weather?latitude=40.7128&longitude=-74.0060
```

**Response:**
```json
{
  "forecast": "Partly Cloudy",
  "temperature_type": "moderate"
}
```

## Temperature Classification

- **Hot**: ≥ 80°F (≥ 27°C)
- **Cold**: ≤ 50°F (≤ 10°C)  
- **Moderate**: 51-79°F (11-26°C)

## Installation and Usage

1. Install dependencies:
```bash
go mod tidy
```

2. Run the application:
```bash
go run main.go
```

The server will start on port 8080. Access it at `http://localhost:8080`.

## Example Usage

### Using curl:
```bash
curl "http://localhost:8080/weather?latitude=40.7128&longitude=-74.0060"
```

### Example coordinates to test:
- New York City: `40.7128, -74.0060`
- Los Angeles: `34.0522, -118.2437`
- Chicago: `41.8781, -87.6298`
- Miami: `25.7617, -80.1918`

## Requirements

- Go 1.21 or later
- Internet connection (for National Weather Service API calls)

## Technical Implementation

The application is built with simplicity in mind:

- **Single handler function** that processes GET requests with query parameters
- **Direct API calls** to National Weather Service endpoints:
  1. `/points/{latitude},{longitude}` - Gets forecast URL
  2. `/gridpoints/{wfo}/{x},{y}/forecast` - Gets forecast data
- **Minimal code structure** with inline HTTP requests and JSON parsing
- **Built-in temperature classification** logic

## Notes

- The National Weather Service API only provides weather data for locations within the United States
- The API requires a User-Agent header, which is automatically included
- Coordinates are validated to ensure they're within valid ranges (latitude: -90 to 90, longitude: -180 to 180)