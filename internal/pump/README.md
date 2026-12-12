# Testing the chan source-filter-sink

To test `monster-pump`, replace `Run` with the following code:

```go
func (s preparedServer) Run() error {
	source := ext.NewChanSource(tickerChan(time.Second * 1))

	filter := flow.NewMap(addUTC, 1)

	sink := ext.NewStdoutSink()

	source.Via(filter).To(sink)
	return nil
}

func tickerChan(repeat time.Duration) chan any {
	ticker := time.NewTicker(repeat)
	oc := ticker.C
	nc := make(chan any)
	go func() {
		for range oc {
			nc <- &message{strconv.FormatInt(time.Now().UTC().UnixNano(), 10)}
		}
	}()
	return nc
}
```
