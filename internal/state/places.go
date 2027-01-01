package state

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// placesPath is the file that remembers, for the overview on this machine, where the last session of
// each host was started. Machines that share their home directory have one each.
func placesPath(dir string) string {
	h, _ := os.Hostname()
	if h == "" {
		h = "local"
	}
	return filepath.Join(dir, "start-places-"+fileName(h)+".json")
}

// StartPlaces returns where the overview started the last session of each host, "screen" or "tmux".
// This machine is "".
func (s *Store) StartPlaces() map[string]string {
	places := map[string]string{}
	if data, err := os.ReadFile(placesPath(s.dir)); err == nil {
		// A damaged file only costs the memory; it is written anew.
		if json.Unmarshal(data, &places) != nil || places == nil {
			return map[string]string{}
		}
	}
	return places
}

// SetStartPlace remembers where a session of host was started.
func (s *Store) SetStartPlace(host, in string) error {
	places := s.StartPlaces()
	if places[host] == in {
		return nil
	}
	places[host] = in
	data, err := json.Marshal(places)
	if err != nil {
		return err
	}
	return writeAtomic(placesPath(s.dir), data)
}
