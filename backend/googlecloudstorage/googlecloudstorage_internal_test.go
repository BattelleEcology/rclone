package googlecloudstorage

import (
	"testing"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/stretchr/testify/assert"
	"google.golang.org/api/storage/v1"
)

func TestSetMetaDataModTime(t *testing.T) {
	created := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := time.Date(2021, 6, 7, 8, 9, 10, 0, time.UTC)
	mtime := time.Date(2019, 11, 12, 13, 14, 15, 0, time.UTC)
	mtimeMeta := map[string]string{metaMtime: mtime.Format(timeFormat)}
	gsutilMeta := map[string]string{metaMtimeGsutil: "1573564455"}

	for _, test := range []struct {
		name            string
		serverModTime   bool
		useCreationTime bool
		metadata        map[string]string
		want            time.Time
	}{
		{"Updated", false, false, nil, updated},
		{"Created", false, true, nil, created},
		{"MetadataPreferred", false, true, mtimeMeta, mtime},
		{"ServerModTimeIgnoresMtime", true, false, mtimeMeta, updated},
		{"ServerModTimeIgnoresGsutilMtime", true, false, gsutilMeta, updated},
		{"ServerModTimeNoMetadata", true, false, nil, updated},
		{"ServerModTimeAndCreationTime", true, true, mtimeMeta, created},
	} {
		t.Run(test.name, func(t *testing.T) {
			o := &Object{fs: &Fs{
				ci:  &fs.ConfigInfo{UseServerModTime: test.serverModTime},
				opt: Options{UseCreationTime: test.useCreationTime},
			}}
			o.setMetaData(&storage.Object{
				TimeCreated: created.Format(timeFormat),
				Updated:     updated.Format(timeFormat),
				Metadata:    test.metadata,
			})
			assert.True(t, test.want.Equal(o.modTime), "got %v want %v", o.modTime, test.want)
		})
	}
}
