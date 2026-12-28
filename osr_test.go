package gdal_test

import (
	"fmt"
	"math"
	"testing"

	gdal "github.com/seerai/godal"
	"github.com/stretchr/testify/assert"
)

func TestToProjJSON(t *testing.T) {
	sr := gdal.CreateSpatialReference(nil)
	err := sr.FromEPSG(4326)
	assert.NoError(t, err)

	pj, err := sr.ToProjJSON()
	assert.NoError(t, err)
	fmt.Println(pj)
}

func TestLinearUnits(t *testing.T) {
	sr := gdal.CreateSpatialReference(nil)
	err := sr.FromURN("urn:ogc:def:crs:EPSG:6.18.3:3857")
	assert.NoError(t, err)

	units, value := sr.LinearUnits()
	assert.Equal(t, "metre", units)
	assert.Equal(t, 1.0, value)

	units, value = sr.TargetLinearUnits("PROJCS")
	assert.Equal(t, "metre", units)
	assert.Equal(t, 1.0, value)
	sr.Destroy()
}

func TestAngularUnits(t *testing.T) {
	sr := gdal.CreateSpatialReference(nil)
	err := sr.FromURN("urn:ogc:def:crs:EPSG::4326")
	assert.NoError(t, err)

	units, value := sr.AngularUnits()
	assert.Equal(t, "degree", units)
	assert.Equal(t, math.Pi/180, value)
	sr.Destroy()
}

func TestPrimeMeridian(t *testing.T) {
	sr := gdal.CreateSpatialReference(nil)
	err := sr.FromEPSG(4326)
	assert.NoError(t, err)

	name, offset := sr.PrimeMeridian()
	assert.Equal(t, "Greenwich", name)
	assert.Equal(t, 0.0, offset)
	sr.Destroy()

	// A prime meridian with a longer name is heap-allocated by GDAL; calling
	// PrimeMeridian repeatedly must not free GDAL-owned memory.
	longName := "A Very Long Prime Meridian Name For Regression Testing"
	wkt := `GEOGCS["Long PM",DATUM["WGS_1984",SPHEROID["WGS 84",6378137,298.257223563]],PRIMEM["` + longName + `",12.5],UNIT["degree",0.0174532925199433]]`
	sr = gdal.CreateSpatialReference(nil)
	assert.NoError(t, sr.FromWKT(wkt))
	for i := 0; i < 3; i++ {
		name, offset = sr.PrimeMeridian()
		assert.Equal(t, longName, name)
		assert.InDelta(t, 12.5, offset, 1e-9)
	}
	sr.Destroy()
}
