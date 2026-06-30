// GoToSocial
// Copyright (C) GoToSocial Authors admin@gotosocial.org
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

//go:build windows

package gtslog

import (
	"os"

	"code.superseriousbusiness.org/gopkg/log"
	"codeberg.org/gruf/go-byteutil"
	"golang.org/x/sys/windows/svc/eventlog"
)

var (
	// eventlog output, only set if enabled.
	sysout *eventlog.Log
)

// EnableSyslog will enabling logging to the syslog at given address.
func EnableSyslog(proto, addr string) (err error) {
	// Windows is weird, you need to first register the event log source otherwaise it shows up as a "unknown log source"
	// While not required as it will still log normally, this requires elevated privileges to run.
	eventlog.InstallAsEventCreate("gotosocial", eventlog.Error|eventlog.Warning|eventlog.Info)
	sysout, err = eventlog.Open(addr)
	if err != nil {
		return err
	}

	// Check syslog.
	if sysout == nil {
		panic("nil syslog output")
	}

	// Get std{out,err}.
	stdout := os.Stdout
	stderr := os.Stderr
	if stdout == nil || stderr == nil {
		panic("nil log output")
	}

	// Set new log output function to include syslog.
	log.SetOutput(func(lvl log.LEVEL, line []byte) {

		// Write to std{out,err}.
		if lvl >= log.ERROR {
			_, _ = stderr.Write(line)
		} else {
			_, _ = stdout.Write(line)
		}

		// Cast to string for write.
		msg := byteutil.B2S(line)

		const max = 2048
		if len(msg) > max {
			// Truncate up to max
			// see: https://www.rfc-editor.org/rfc/rfc5424.html#section-6.1
			msg = msg[:max]
		}

		// Write
		// at level.
		switch lvl {
		case log.TRACE, log.DEBUG:
			// Windows Event Viewer does not have equivalent Debug function
			_ = sysout.Info(1, msg)
		case log.INFO:
			_ = sysout.Info(2, msg)
		case log.WARN:
			_ = sysout.Warning(3, msg)
		case log.ERROR:
			_ = sysout.Error(4, msg)
		case log.PANIC:
			// Windows Event Viewer does not have equivalent Crit function
			_ = sysout.Error(5, msg)
		}
	})

	return nil
}
