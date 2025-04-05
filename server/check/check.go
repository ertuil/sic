package check

import (
	"regexp"
	"sic/server/config"
)

// GetGroupConfig retrieves the group configuration for a given device name.
func GetGroupConfig(deviceName string) (config.Group, error) {
	
	conf := config.Conf

	var selectedConf config.Group

	for group := range conf.Groups {
		for _, match_device := range conf.Groups[group].DeviceName {
			if len(match_device) >= 3 && match_device[0] == '~' {
				match_rule := match_device[2:]
				if matched, err := regexp.MatchString(match_rule, deviceName); err == nil && matched {
					selectedConf = conf.Groups[group]
					break
				}
			} else {
				if match_device == deviceName {
					selectedConf = conf.Groups[group]
					break
				}
			}
		}
	}

	return selectedConf, nil
}