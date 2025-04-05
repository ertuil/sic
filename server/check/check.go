package check

import (
	"log/slog"
	"regexp"
	"sic/server/config"
	"sic/server/database"
	"time"

	"gorm.io/gorm"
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

func FullCheck(tx *gorm.DB, fils []config.FIL, device_name string, receive_time time.Time, hash_list map[string]string, url_list map[string]string) (error) {
	for _, fil := range fils {
		matched_filename_hash := ""
		for filename, filehash := range hash_list {
			if filename == fil.Filename {
				matched_filename_hash = filehash
				break
			}
		}

		if matched_filename_hash == "" {
			slog.Warn("File not found in submitted hash list", "filename", fil.Filename)
			new_check := database.SIVCheck{
				DeviceName: device_name,
				Time:       receive_time,
				Status:     1,
				Filename:   fil.Filename,
				Message:    "Not Submitted",
			}
			tx.Save(&new_check)
			break
		}

		ret := tx.Find(&database.FileHash{} , map[string]interface{}{"filename": fil.Filename, "hash": matched_filename_hash})
		if ret.RowsAffected == 0 {
			if fil.UpdateType == "trust" {
				// Trust the source: automatically update hash from the source
				new_hash := database.FileHash{
					Filename: fil.Filename,
					Hash:     matched_filename_hash,
				}
				tx.Save(&new_hash)
				slog.Debug("Trust update hash", "filename", fil.Filename, "hash", matched_filename_hash, "device", device_name)
				new_check := database.SIVCheck{
					DeviceName: device_name,
					Time:       receive_time,
					Status:     0,
					Filename:  fil.Filename,
					Hash:      matched_filename_hash,
					Message:   "Trust Update",
				}
				tx.Save(&new_check)
			} else if fil.UpdateType == "auto" {
				pkg_name := fil.PackageName
				if pkg_url, ok := url_list[pkg_name]; ok {
					slog.Debug("Start Online Check package", "pkg_url", pkg_url, "filename", fil.Filename, "package", pkg_name)
					h, err := OnlineCheck(fil.Filename, pkg_name, pkg_url)
					if err != nil {
						slog.Warn("Online check error", "filename", fil.Filename, "error", err)
					}
					new_hash := database.FileHash{
						Filename: fil.Filename,
						Hash:     h,
					}
					tx.Save(&new_hash)

					new_check := database.SIVCheck{
						DeviceName: device_name,
						Time:       receive_time,
						Status:     0,
						Filename:  fil.Filename,
						Hash:      matched_filename_hash,
						Message:   "Automatically Update",
					}

					if h != matched_filename_hash {
						new_check.Status = 1
						new_check.Message = "Not Match"
					}
					tx.Save(&new_check)
				} else {
					slog.Warn("Package URL not found", "filename", fil.Filename, "package", pkg_name)
					new_check := database.SIVCheck{
						DeviceName: device_name,
						Time:       receive_time,
						Status:     1,
						Filename:   fil.Filename,
						Hash:       matched_filename_hash,
						Message:    "Not Match",
					}
					tx.Save(&new_check)
				}
			} else {
				// Otherwise, report the hash as not found
				slog.Warn("File hash not find in database", "filename", fil.Filename, "hash", matched_filename_hash)
				new_check := database.SIVCheck{
					DeviceName: device_name,
					Time:       receive_time,
					Status:     1,
					Filename:   fil.Filename,
					Hash:       matched_filename_hash,
					Message:    "Not Match",
				}
				tx.Save(&new_check)
			}
		} else {
			slog.Debug("File hash found in database", "filename", fil.Filename, "hash", matched_filename_hash)
			new_check := database.SIVCheck{
				DeviceName: device_name,
				Time:       receive_time,
				Status:     0,
				Filename:   fil.Filename,
				Hash:       matched_filename_hash,
				Message:    "OK",
			}
			tx.Save(&new_check)
		}
	}
	return nil
}