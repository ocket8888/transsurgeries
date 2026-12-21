/*
 * Copyright (C) 2026 ocket8888
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR a PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func pathSepFunc(r rune) bool {
	return r == os.PathSeparator
}

// Config holds the information about how the running server is configured.
type Config struct {
	AssetsDir string
}

// Check checks that the Config is usable.
func (c Config) Check() error {
	_, err := os.ReadDir(c.AssetsDir)
	if err != nil {
		return fmt.Errorf("failed to read assets directory: %w", err)
	}
	return nil
}

// SurgeonDir gets the directory for assets relating to a given Surgeon
// according to that surgeon's ID.
func (c Config) SurgeonDir(id uint64) string {
	assetsDir := strings.TrimRightFunc(c.AssetsDir, pathSepFunc)
	return assetsDir + string(os.PathSeparator) + strconv.FormatUint(id, 10)
}
