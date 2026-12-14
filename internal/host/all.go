package host

import (
	"sync"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/sessions"
)

// FromConfig returns the remote hosts of the configuration whose sessions are shown, which are
// all but the relay-only ones.
func FromConfig(c config.Config) []Host {
	var hosts []Host
	for _, h := range c.Hosts {
		if !h.RelayOnly {
			hosts = append(hosts, NewRemote(h.Name, h.SSH, h.Binary))
		}
	}
	return hosts
}

// RelayOnlyFromConfig returns the relay-only hosts of the configuration, which only the relay of
// messages between agents uses.
func RelayOnlyFromConfig(c config.Config) []Host {
	var hosts []Host
	for _, h := range c.Hosts {
		if h.RelayOnly {
			hosts = append(hosts, NewRelayRemote(h.Name, h.SSH, h.Binary))
		}
	}
	return hosts
}

// FromConfigHost returns the remote host h of the configuration.
func FromConfigHost(h config.Host) Host {
	if h.RelayOnly {
		return NewRelayRemote(h.Name, h.SSH, h.Binary)
	}
	return NewRemote(h.Name, h.SSH, h.Binary)
}

// IsRelayOnly reports whether h is reached only for the relay.
func IsRelayOnly(h Host) bool {
	r, ok := h.(interface{ RelayOnly() bool })
	return ok && r.RelayOnly()
}

// Problem is something that went wrong with one host while listing. With Warn set, the
// sessions of the host are still listed.
type Problem struct {
	Host string
	Err  error
	Warn bool
}

// ListAll lists the sessions of all hosts at the same time and sorts them together. groupByHost
// is the overview.group_by_host setting; see sessions.Sort.
func ListAll(hosts []Host, groupByHost bool) ([]sessions.Info, []Problem) {
	type result struct {
		list sessions.Listing
		err  error
	}
	results := make([]result, len(hosts))
	var wg sync.WaitGroup
	for i, h := range hosts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			list, err := h.List()
			results[i] = result{list, err}
		}()
	}
	wg.Wait()
	var all []sessions.Info
	var problems []Problem
	for i, r := range results {
		name := hosts[i].Name()
		if r.err != nil {
			problems = append(problems, Problem{Host: name, Err: r.err})
			continue
		}
		if r.list.Warn != nil {
			problems = append(problems, Problem{Host: name, Err: r.list.Warn, Warn: true})
		}
		all = append(all, r.list.Sessions...)
	}
	sessions.Sort(all, groupByHost)
	return all, problems
}
