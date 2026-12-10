package openstack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aravindh-murugesan/openstack-snapsentry-go/internal/cloud"
	"github.com/gophercloud/gophercloud/v2"
)

func TestDeleteSnapshot(t *testing.T) {
	tests := []struct {
		name        string
		deleteCode  int
		forceCode   int
		wantErr     bool
		wantForce   bool
		wantDeletes int
	}{
		{name: "accepted", deleteCode: 202, wantDeletes: 1},
		{name: "already gone", deleteCode: 404, wantDeletes: 1},
		{name: "forbidden", deleteCode: 403, wantErr: true, wantDeletes: 1},
		{name: "conflict", deleteCode: 409, wantErr: true, wantDeletes: 1},
		{name: "server error is retried", deleteCode: 500, wantErr: true, wantDeletes: 2},
		{name: "force delete accepted", deleteCode: 400, forceCode: 202, wantForce: true, wantDeletes: 1},
		{name: "force delete already gone", deleteCode: 400, forceCode: 404, wantForce: true, wantDeletes: 1},
		{name: "force delete forbidden", deleteCode: 400, forceCode: 403, wantErr: true, wantForce: true, wantDeletes: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deletes, forced := 0, false
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodDelete {
					deletes++
					w.WriteHeader(tt.deleteCode)
					return
				}
				forced = true
				w.WriteHeader(tt.forceCode)
			}))
			defer srv.Close()

			c := &Client{
				RetryConfig: cloud.RetryConfig{
					MaxRetries:       1,
					BaseDelay:        time.Millisecond,
					MaxDelay:         time.Millisecond,
					OperationTimeout: 5 * time.Second,
				},
				BlockStorageClient: &gophercloud.ServiceClient{
					ProviderClient: &gophercloud.ProviderClient{},
					Endpoint:       srv.URL + "/",
				},
			}

			_, err := c.DeleteSnapshot(context.Background(), "snap-1")
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if forced != tt.wantForce {
				t.Errorf("force delete called = %v, want %v", forced, tt.wantForce)
			}
			if deletes != tt.wantDeletes {
				t.Errorf("delete calls = %d, want %d", deletes, tt.wantDeletes)
			}
		})
	}
}
