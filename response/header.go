package response

import (
	"net"
	"os"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

var serverID = defaultServerID()

func defaultServerID() string {
	name, _ := os.Hostname()
	id, _ := gmd5.Encrypt(name + getMacAddressStr())
	return id
}

// SetDefaultResponseHeader 只写当前响应。Server 标识由应用在启动前设置。
func SetDefaultResponseHeader(r *ghttp.Request) {
	r.Response.Header().Set("Server-Id", serverID)
	r.Response.Header().Set("Server-Timing", gconv.String(gtime.Now().Sub(r.EnterTime).Milliseconds())) // request timing(ms)
}

func getMacAddressStr() (mac string) {
	netInterfaces, err := net.Interfaces()
	if err != nil {
		return "00:00:00:00:00:00"
	}
	for _, netInterface := range netInterfaces {
		macAddr := netInterface.HardwareAddr.String()
		if len(macAddr) == 0 {
			continue
		}
		mac += macAddr
	}
	if len(mac) == 0 {
		return "00:00:00:00:00:00"
	}
	return
}
