package model

import (
	"encoding/json"
	"errors"
	"time"
)

const layoutData = "2006-01-02"

// Data é uma data sem horário, no formato AAAA-MM-DD em JSON.
type Data time.Time

func (d Data) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(d).Format(layoutData))
}

func (d *Data) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	t, err := time.Parse(layoutData, s)
	if err != nil {
		return errors.New("data inválida, use AAAA-MM-DD")
	}
	*d = Data(t)
	return nil
}

func (d Data) IsZero() bool { return time.Time(d).IsZero() }
