// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/crdcheck"
	"github.com/highfivelabs/krm-rest-runtime/descriptor"
	"k8s.io/apiextensions-apiserver/pkg/apis/apiextensions"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	structuralschema "k8s.io/apiextensions-apiserver/pkg/apiserver/schema"
	"k8s.io/apiextensions-apiserver/pkg/apiserver/schema/pruning"
	"k8s.io/apimachinery/pkg/runtime"
	utiljson "k8s.io/apimachinery/pkg/util/json"
)

// The API server keeps every field of every kind's sample. TestExamplesMatchCRDs
// does not see a field dropped from an object whose schema has no properties.
func TestAPIServerKeepsSampleFields(t *testing.T) {
	f, err := descriptor.Parse(Types)
	if err != nil {
		t.Fatal(err)
	}
	crds, err := crdcheck.Load(os.DirFS("config/crds"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range f.Kinds {
		k := &f.Kinds[i]
		s := crdcheck.Schema(crds[k.Kind+"."+k.Group], k.Version)
		if s == nil {
			t.Errorf("%s.%s: no CRD", k.Kind, k.Group)
			continue
		}
		internal := &apiextensions.JSONSchemaProps{}
		if err := apiextensionsv1.Convert_v1_JSONSchemaProps_To_apiextensions_JSONSchemaProps(s, internal, nil); err != nil {
			t.Fatal(err)
		}
		structural, err := structuralschema.NewStructural(internal)
		if err != nil {
			t.Errorf("%s: %v", k.Kind, err)
			continue
		}
		spec := runtime.DeepCopyJSON(jsonMap(t, k.Sample))
		obj := map[string]any{"apiVersion": k.Group + "/" + k.Version, "kind": k.Kind, "spec": spec}
		want := runtime.DeepCopyJSON(obj)
		pruning.Prune(obj, structural, true)
		if !reflect.DeepEqual(want, obj) {
			t.Errorf("%s: the API server drops part of the sample\nwant %v\ngot  %v", k.Kind, want["spec"], obj["spec"])
		}
	}
}

// jsonMap is v as JSON decodes it (whole numbers as int64).
func jsonMap(t *testing.T, v map[string]any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]any{}
	if err := utiljson.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}
