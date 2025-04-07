package check

import (
	"errors"
	"strings"
)

func OnlineCheck(filename string, pkg_name string, pkg_url string) (h string, err error) {
	if strings.Contains(pkg_url, ".deb") {
		return DebCheck(filename, pkg_name, pkg_url)
	} else if strings.Contains(pkg_url, ".rpm") {
		return RpmCheck(filename, pkg_name, pkg_url)
	}
	return "", errors.New("unknown package type")
}
