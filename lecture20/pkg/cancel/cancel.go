package cancel

type Cnl chan struct{}

func (c Cnl) Cancel() {
	c <- struct{}{}
}