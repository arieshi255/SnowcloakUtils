package files

import (
	"fmt"
	"strconv"
	"testing"
)

func TestCalculateConnectionStatistics(t *testing.T) {
	connStats := CalculateConnectionStatistics()
	fmt.Printf(" Download: %s bytes/s\n Upload: %s bytes/s\n Estimated Client Slots: %s\n Estimated Internal Slots: %s\n", strconv.FormatUint(connStats.downloadBytes, 10), strconv.FormatUint(connStats.uploadBytes, 10), strconv.Itoa(int(connStats.uploadSlots)), strconv.Itoa(int(connStats.downloadSlots)))

}
