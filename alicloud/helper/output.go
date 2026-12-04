package helper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/user"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// GetUserHomeDir returns the current user's home directory.
func GetUserHomeDir() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("Get current user got an error: %#v.", err)
	}
	return usr.HomeDir, nil
}

// WriteToFile persists data to filePath: strings are written raw, other
// types are JSON-marshaled first. A leading "~" expands to the user's home
// directory. An existing target file is removed before writing.
func WriteToFile(filePath string, data interface{}) error {
	return writeToFile(filePath, data, 422)
}

// WriteToFilePrivate persists data like WriteToFile but creates the target
// file with owner-only permissions (0o600), for results that carry personal
// data such as the contact email addresses and phone numbers a data source
// exports. An existing target file is removed before writing so the mode
// applies at creation: ioutil.WriteFile only applies the mode when it creates
// the file, and the legacy mode 422 (0o646) on a reused path would leave the
// group and other permission bits in place.
func WriteToFilePrivate(filePath string, data interface{}) error {
	return writeToFile(filePath, data, 0o600)
}

// writeToFile is the WriteToFile implementation; mode is the permission bits
// the target file is created with.
func writeToFile(filePath string, data interface{}, mode os.FileMode) error {
	var out string
	switch data.(type) {
	case string:
		out = data.(string)
		break
	case nil:
		return nil
	default:
		bs, err := json.MarshalIndent(data, "", "\t")
		if err != nil {
			return fmt.Errorf("MarshalIndent data %#v got an error: %#v", data, err)
		}
		out = string(bs)
	}

	if strings.HasPrefix(filePath, "~") {
		home, err := GetUserHomeDir()
		if err != nil {
			return err
		}
		if home != "" {
			filePath = strings.Replace(filePath, "~", home, 1)
		}
	}

	if _, err := os.Stat(filePath); err == nil {
		if err := os.Remove(filePath); err != nil {
			return err
		}
	}

	return ioutil.WriteFile(filePath, []byte(out), mode)
}

// DataResourceIdHash generates a hash for the set hash function used by
// data source IDs.
func DataResourceIdHash(ids []string) string {
	var buf bytes.Buffer

	for _, id := range ids {
		buf.WriteString(fmt.Sprintf("%s-", id))
	}

	return fmt.Sprintf("%d", Hashcode(buf.String()))
}

func DataResourceWriteOutputFile(output types.String, objects []map[string]interface{}) error {
	if output.IsNull() || output.IsUnknown() || output.ValueString() == "" {
		return nil
	}

	if err := WriteToFile(output.ValueString(), objects); err != nil {
		return err
	}

	return nil
}
