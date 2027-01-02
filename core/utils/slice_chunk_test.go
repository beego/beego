// Copyright 2014 beego Author. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package utils

import (
	"reflect"
	"testing"
)

func TestSliceChunkRemainder(t *testing.T) {
	tests := []struct {
		in   []interface{}
		size int
		want [][]interface{}
	}{
		{[]interface{}{1, 2, 3, 4, 5}, 2, [][]interface{}{{1, 2}, {3, 4}, {5}}},
		{[]interface{}{1, 2, 3, 4}, 2, [][]interface{}{{1, 2}, {3, 4}}},
		{[]interface{}{1, 2}, 3, [][]interface{}{{1, 2}}},
		{[]interface{}{1, 2, 3}, 3, [][]interface{}{{1, 2, 3}}},
		{[]interface{}{1, 2, 3, 4, 5}, 3, [][]interface{}{{1, 2, 3}, {4, 5}}},
	}
	for _, tt := range tests {
		if got := SliceChunk(tt.in, tt.size); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("SliceChunk(%v, %d) = %v, want %v", tt.in, tt.size, got, tt.want)
		}
	}
}
