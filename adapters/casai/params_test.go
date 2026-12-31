package casai

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/prebid/prebid-server/v4/openrtb_ext"
)

func TestValidParams(t *testing.T) {
	validator, err := openrtb_ext.NewBidderParamsValidator("../../static/bidder-params")
	if err != nil {
		t.Fatalf("Failed to fetch the json schema. %v", err)
	}

	for _, p := range validParams {
		if err := validator.Validate(openrtb_ext.BidderCasai, json.RawMessage(p)); err != nil {
			t.Errorf("Schema rejected valid params: %s", p)
		}
	}
}

func TestInvalidParams(t *testing.T) {
	validator, err := openrtb_ext.NewBidderParamsValidator("../../static/bidder-params")
	if err != nil {
		t.Fatalf("Failed to fetch the json schema. %v", err)
	}

	for _, p := range invalidParams {
		if err := validator.Validate(openrtb_ext.BidderCasai, json.RawMessage(p)); err == nil {
			t.Errorf("Schema allowed invalid params: %s", p)
		}
	}
}

var validParams = []string{
	`{"supplyid": "testSupplyId1"}`,
	`{"supplyid": "NID52iOxXk53mKpg7pW4", "region": "us"}`,
	`{"supplyid": "d2giok5jrphilkxtxdmn", "region": "eu"}`,
	`{"supplyid": "A", "region": "sgp"}`,
	`{"supplyid": "` + strings.Repeat("a", 30) + `", "region": "us"}`,
}

var invalidParams = []string{
	``,
	`null`,
	`true`,
	`5`,
	`[]`,
	`{}`,
	`{"region": "us"}`,
	`{"supplyid": "", "region": "us"}`,
	`{"supplyid": 42, "region": "us"}`,
	`{"supplyid": null, "region": "us"}`,
	`{"supplyid": "a-b", "region": "us"}`,
	`{"supplyid": "a_b", "region": "us"}`,
	`{"supplyid": "a.b", "region": "us"}`,
	`{"supplyid": "a b", "region": "us"}`,
	`{"supplyid": "a&b=c", "region": "us"}`,
	`{"supplyid": "` + strings.Repeat("a", 31) + `", "region": "us"}`,
	`{"supplyid": "testSupplyId1", "region": "asia"}`,
	`{"supplyid": "testSupplyId1", "region": "US"}`,
	`{"supplyid": "testSupplyId1", "region": ""}`,
	`{"supplyid": "testSupplyId1", "region": null}`,
	`{"supplyId": "testSupplyId1", "region": "us"}`,
}
