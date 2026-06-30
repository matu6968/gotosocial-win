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

//go:build unix

package gtslog

import (
	"log/syslog"
	"os"

	"code.superseriousbusiness.org/gopkg/log"
	"codeberg.org/gruf/go-byteutil"
)

// EnableSyslog will enabling logging to the syslog at given address.
func EnableSyslog(proto, addr string) error {
	sysout, err := syslog.Dial(proto, addr, 0, "gotosocial")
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
			_ = sysout.Debug(msg)
		case log.INFO:
			_ = sysout.Info(msg)
		case log.WARN:
			_ = sysout.Warning(msg)
		case log.ERROR:
			_ = sysout.Err(msg)
		case log.PANIC:
			_ = sysout.Crit(msg)
		}
	})

	return nil
}
