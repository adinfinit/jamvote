package event

import (
	"testing"

	"cloud.google.com/go/datastore"
)

func TestCommentsNotIndexed(t *testing.T) {
	props, err := datastore.SaveStruct(&Ballot{Aspects: DefaultAspects})
	if err != nil {
		t.Fatal(err)
	}

	comments := 0
	for _, aspect := range props {
		entity, ok := aspect.Value.(*datastore.Entity)
		if !ok {
			continue
		}
		for _, prop := range entity.Properties {
			if prop.Name == "Comment" {
				comments++
				if !prop.NoIndex {
					t.Errorf("%s.Comment is indexed, long comments cannot be saved", aspect.Name)
				}
			}
		}
	}
	if comments != len(AspectNames) {
		t.Errorf("found %d comments, expected %d", comments, len(AspectNames))
	}
}
