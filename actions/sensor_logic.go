package actions

func (one Sensor) Or(another Sensor) Sensor {
	return func() bool {
		return one() || another()
	}
}

func (one Sensor) And(another Sensor) Sensor {
	return func() bool {
		return one() && another()
	}
}
