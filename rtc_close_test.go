package engine

import (
	"io"
	"testing"

	"github.com/pion/ion/proto/rtc"
)

type fakeSignaller struct{}

func (fakeSignaller) Send(*rtc.Request) error   { return nil }
func (fakeSignaller) Recv() (*rtc.Reply, error) { return nil, io.EOF }
func (fakeSignaller) CloseSend() error          { return nil }

func TestRTCCloseIsIdempotent(t *testing.T) {
	r := NewRTCWithSignaller(fakeSignaller{})

	r.Close()
	r.Close()
}
