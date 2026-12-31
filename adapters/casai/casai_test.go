package casai

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/prebid/openrtb/v20/openrtb2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/prebid/prebid-server/v4/adapters"
	"github.com/prebid/prebid-server/v4/adapters/adapterstest"
	"github.com/prebid/prebid-server/v4/config"
	"github.com/prebid/prebid-server/v4/openrtb_ext"
)

const testEndpoint = "https://lb-{{.Region}}.test.endpoint.com?supplyId={{.SupplyId}}"

func TestJsonSamples(t *testing.T) {
	bidder, buildErr := Builder(openrtb_ext.BidderCasai, config.Adapter{Endpoint: testEndpoint}, config.Server{})
	require.NoError(t, buildErr)

	adapterstest.RunJSONBidderTest(t, "casaitest", bidder)
}

func TestEndpointTemplateMalformed(t *testing.T) {
	_, buildErr := Builder(openrtb_ext.BidderCasai, config.Adapter{Endpoint: "{{Malformed}}"}, config.Server{})

	assert.Error(t, buildErr)
}

// The JSON tests compare the outgoing requests only, so they do not show a change of the
// incoming request.
func TestMakeRequestsKeepsIncomingRequest(t *testing.T) {
	bidder, buildErr := Builder(openrtb_ext.BidderCasai, config.Adapter{Endpoint: testEndpoint}, config.Server{})
	require.NoError(t, buildErr)

	request := &openrtb2.BidRequest{
		ID:  "test-request-id",
		Cur: []string{"EUR"},
		Imp: []openrtb2.Imp{{
			ID:     "imp-1",
			Banner: &openrtb2.Banner{Format: []openrtb2.Format{{W: 300, H: 250}}},
			Video:  &openrtb2.Video{MIMEs: []string{"video/mp4"}},
			Ext:    json.RawMessage(`{"bidder":{"supplyid":"testSupplyId1","region":"us"},"gpid":"/1/slot"}`),
		}},
	}
	before, err := json.Marshal(request)
	require.NoError(t, err)

	requests, errs := bidder.MakeRequests(request, &adapters.ExtraRequestInfo{})
	require.Empty(t, errs)
	require.Len(t, requests, 2)

	after, err := json.Marshal(request)
	require.NoError(t, err)
	assert.JSONEq(t, string(before), string(after))
}

// The JSON tests do not compare the bid metadata.
func TestMakeBidsSetsAdvertiserDomains(t *testing.T) {
	bidder, buildErr := Builder(openrtb_ext.BidderCasai, config.Adapter{Endpoint: testEndpoint}, config.Server{})
	require.NoError(t, buildErr)

	testCases := []struct {
		name     string
		bid      string
		expected *openrtb_ext.ExtBidPrebidMeta
	}{
		{
			name:     "adomain present",
			bid:      `{"id":"bid-1","impid":"imp-1","price":1.5,"mtype":1,"adomain":["advertiser.com","brand.com"]}`,
			expected: &openrtb_ext.ExtBidPrebidMeta{AdvertiserDomains: []string{"advertiser.com", "brand.com"}},
		},
		{
			name:     "adomain empty",
			bid:      `{"id":"bid-1","impid":"imp-1","price":1.5,"mtype":1,"adomain":[]}`,
			expected: nil,
		},
		{
			name:     "adomain missing",
			bid:      `{"id":"bid-1","impid":"imp-1","price":1.5,"mtype":1}`,
			expected: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			response, errs := bidder.MakeBids(&openrtb2.BidRequest{}, &adapters.RequestData{}, &adapters.ResponseData{
				StatusCode: http.StatusOK,
				Body:       []byte(`{"id":"test-request-id","cur":"USD","seatbid":[{"bid":[` + tc.bid + `]}]}`),
			})

			require.Empty(t, errs)
			require.Len(t, response.Bids, 1)
			assert.Equal(t, tc.expected, response.Bids[0].BidMeta)
		})
	}
}
