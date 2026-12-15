package actions

func NewInstance(fn func()) Runner {
	return func() ActionResult {
		fn()
		return ResponseClose
	}
}
func NewEndless(fn func()) Runner {
	return func() ActionResult {
		fn()
		return ResponseOk
	}
}

func NewSequence(fn ...Runner) Runner {
	return func() ActionResult {
		if len(fn) == 0 {
			return ResponseClose
		} else {
			if fn[0]() == ResponseClose {
				fn = fn[1:]
			}
			return ResponseOk
		}
	}
}

func NewConnected(s Sensor, r Runner) Runner {
	return func() ActionResult {
		if s() {
			return r()
		}
		return ResponseOk
	}
}
