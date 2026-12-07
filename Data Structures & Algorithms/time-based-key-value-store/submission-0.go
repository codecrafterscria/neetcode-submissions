type TimeMap struct {
	Map map[string][]TimeVal
}

type TimeVal struct {
	Timestamp int
	Val string
}

func Constructor() TimeMap {
	return TimeMap{
		Map: map[string][]TimeVal{},
	}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	if _, ok := this.Map[key]; !ok {
		this.Map[key] = []TimeVal{}
	}
	this.Map[key] = append(this.Map[key], TimeVal{
		Timestamp: timestamp,
		Val: value,
	})	
}

func (this *TimeMap) Get(key string, timestamp int) string {
	vals, ok := this.Map[key]
	if !ok {
		return ""
	}

	if len(vals) == 1 {
		if vals[0].Timestamp <= timestamp {
			return vals[0].Val
		}
		return ""
	}

	for i := len(vals) - 1; i >= 0; i -- {
		if vals[i].Timestamp <= timestamp {
			return vals[i].Val
		}
	}

	return ""

	// l := 0
	// r := len(vals) - 1

	// for l <= r {
	// 	m := l + (r - l) / 2

	// 	if vals[m].Timestamp
	// }
}
