package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	coordinateEmiter        = time.Second
	trunkCount       int    = 5
	wsEndpoint       string = "ws://127.0.0.1:3000"
)

type SensorData struct {
	SensorID uuid.UUID `json:"sensorid"`
	Lat      float64   `json:"lat"`
	Long     float64   `json:"long"`
}

func NewSensorData(id uuid.UUID) *SensorData {
	lat, long := getLngLat()
	return &SensorData{
		SensorID: id,
		Lat:      lat,
		Long:     long,
	}
}
func getCoordination() float64 {
	coordi := float64(rand.Intn(100) + 1)
	n := rand.Float64()
	return coordi + n
}
func getLngLat() (float64, float64) {
	return getCoordination(), getCoordination()
}
func getSensorIds(n int) []uuid.UUID {
	ids := []uuid.UUID{}
	for range n {
		id := uuid.New()
		ids = append(ids, id)
	}
	return ids
}
func sendSensorDate(conn *websocket.Conn, data []*SensorData) error {
	// json, err := json.Marshal(data)
	return conn.WriteJSON(data)
}
func main() {
	sensorIds := getSensorIds(trunkCount)
	conn, _, err := websocket.DefaultDialer.Dial(wsEndpoint, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	sensors := []*SensorData{}
	for _, id := range sensorIds {
		sd := NewSensorData(id)
		sensors = append(sensors, sd)
		fmt.Println("sensor data = ", sd)
		time.Sleep(coordinateEmiter)
	}
	sendSensorDate(conn, sensors)
}
