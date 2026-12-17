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

func (one Sensor) Not() Sensor {
	return func() bool {
		return !one()
	}
}

func (one Sensor) Xor(another Sensor) Sensor {
	return func() bool {
		return one() != another()
	}
}

// Xnor 返回两个传感器结果相同时为真, 不同时为假的新传感器
func (one Sensor) Xnor(another Sensor) Sensor {
	return func() bool {
		return one() == another()
	}
}

func (one Sensor) Nand(another Sensor) Sensor {
	return func() bool {
		return !(one() && another())
	}
}

func (one Sensor) Nor(another Sensor) Sensor {
	return func() bool {
		return !(one() || another())
	}
}

// Implies 返回原传感器为假或另一个传感器为真时为真, 仅原传感器为真且另一个为假时为假的新传感器
func (one Sensor) Implies(another Sensor) Sensor {
	return func() bool {
		return !one() || another()
	}
}
