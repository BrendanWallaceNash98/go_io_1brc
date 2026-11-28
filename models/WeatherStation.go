package models

import (
	"fmt"
	"math"
	"sync"
)

type WeatherStation struct {
	Name  string
	Min   float64
	Max   float64
	Sum   float64
	Count int
	Avg   float64
}

type WeatherStations struct {
	WeatherStationsMap  map[string]*WeatherStation
	WeatherStationsName []string
	Mu                  sync.RWMutex
}

func IntialiseWeatherStations() *WeatherStations {
	wsMap := make(map[string]*WeatherStation)
	var wsSlice []string
	WeatherStationsObj := WeatherStations{
		WeatherStationsMap:  wsMap,
		WeatherStationsName: wsSlice,
		Mu:                  sync.RWMutex{},
	}

	return &WeatherStationsObj
}

func (ws *WeatherStations) AddCalculatedWeatherStation(name string, tmp float64) {
	ws.Mu.Lock()
	defer ws.Mu.Unlock()

	val, exists := ws.WeatherStationsMap[name]
	if exists {
		val.AddNewValue(tmp)
	} else {
		ws.AddWeatherStation(name, tmp)
	}
}

func (ws *WeatherStation) InitialiseWeatherStation(name string, temp float64) {
	ws.Name = name
	ws.Min = temp
	ws.Max = temp
	ws.Sum = temp
	ws.Count = 1
}

func (ws *WeatherStation) AddNewValue(temp float64) {
	ws.Sum = ws.Sum + temp
	ws.Count = ws.Count + 1

	if temp < ws.Min {
		ws.Min = temp
		return
	}

	if temp > ws.Max {
		ws.Max = temp
		return
	}
}

func (ws *WeatherStation) MergeStations(_ws *WeatherStation) error {
	if ws.Name != _ws.Name {
		return fmt.Errorf("not the same weatherstation, should not merge")
	}
	ws.Count += _ws.Count
	ws.Sum += _ws.Sum
	if ws.Min > _ws.Min {
		ws.Min = _ws.Min
	}
	if ws.Max < _ws.Max {
		ws.Max = _ws.Max
	}
	return nil
}

func (ws *WeatherStation) CalAverageTemp() {
	avg := ws.Sum / float64(ws.Count)
	ratio := math.Pow(10, 1.0)
	ws.Avg = math.Round(avg*ratio) / ratio
}

func (ws *WeatherStations) AddWeatherStation(name string, tmp float64) {
	ws.WeatherStationsMap[name] = &WeatherStation{}
	ws.WeatherStationsMap[name].InitialiseWeatherStation(name, tmp)
	ws.WeatherStationsName = append(ws.WeatherStationsName, name)
}
