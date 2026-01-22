//go:build !linux

package device

import (
	"github.com/giangv11/wireguard-go1/conn"
	"github.com/giangv11/wireguard-go1/rwcancel"
)

func (device *Device) startRouteListener(bind conn.Bind) (*rwcancel.RWCancel, error) {
	return nil, nil
}

