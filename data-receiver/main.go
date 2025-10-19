package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	// wsEndpoint string = "ws://127.0.0.1:3000"
	wsPort = ":3000"
)

type SensorData struct {
	SensorID uuid.UUID `json:"sensorid"`
	Lat      float64   `json:"lat"`
	Long     float64   `json:"long"`
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer conn.Close()
	for {
		_, msgByte, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("Error while receiving from ws-37", err)
			break
		}
		sd := SensorData{}
		json.Unmarshal(msgByte, &sd)
		fmt.Println(sd)
	}
}

func main() {
	http.HandleFunc("/", wsHandler)
	fmt.Println("receiveing data......", wsPort)
	http.ListenAndServe(wsPort, nil)
}
