package domain

import "time"

type TrafficMinute struct {
	TimeBucket time.Time // truncado a minuto

	IP string

	Direction string // inbound | outbound

	Bytes uint64
}
