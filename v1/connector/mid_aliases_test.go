package connector

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestConnectorMIDAliasesRoundTrip(t *testing.T) {
	var c Connector
	if err := json.Unmarshal([]byte(`{"library":"adyen","configurationID":"cfg","midAliases":["TotalSecurity_US","12354689981"]}`), &c); err != nil {
		t.Fatal(err)
	}
	if want := []string{"TotalSecurity_US", "12354689981"}; !reflect.DeepEqual(c.MIDAliases, want) {
		t.Errorf("MIDAliases = %v, want %v", c.MIDAliases, want)
	}
	if out, _ := json.Marshal(c); !strings.Contains(string(out), `"midAliases":["TotalSecurity_US","12354689981"]`) {
		t.Errorf("midAliases not written back: %s", out)
	}
}

func TestConnectorWithoutMIDAliasesOmitsThem(t *testing.T) {
	out, _ := json.Marshal(Connector{Library: "adyen", ConfigurationID: "cfg"})
	if strings.Contains(string(out), "midAliases") {
		t.Errorf("an empty alias list should be omitted: %s", out)
	}
}
