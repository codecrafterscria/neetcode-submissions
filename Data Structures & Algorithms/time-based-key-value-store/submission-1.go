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

	res := ""

	l := 0
	r := len(vals) - 1

	for l <= r {
		m := l + (r - l) / 2

		if vals[m].Timestamp <= timestamp {
			res = vals[m].Val
			l = m + 1
		} else {
			r = m - 1
		}
	}

	return res
}
