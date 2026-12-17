package scanner

import (
	"context"
	"testing"
)

func TestMetricSpecsForResource(t *testing.T) {
	tests := []struct {
		resourceType string
		wantNS       string
		wantDim      string
		wantCount    int
	}{
		{"aws_instance", "AWS/EC2", "InstanceId", 3},
		{"aws_db_instance", "AWS/RDS", "DBInstanceIdentifier", 3},
		{"aws_lambda_function", "AWS/Lambda", "FunctionName", 3},
		{"aws_s3_bucket", "", "", 0},
	}

	for _, tc := range tests {
		ns, dim, specs := metricSpecsForResource(tc.resourceType)
		if ns != tc.wantNS || dim != tc.wantDim || len(specs) != tc.wantCount {
			t.Errorf("metricSpecsForResource(%q) = (%q, %q, %d), want (%q, %q, %d)",
				tc.resourceType, ns, dim, len(specs), tc.wantNS, tc.wantDim, tc.wantCount)
		}
	}
}

func TestGetResourceMetricsUnsupportedTypeReturnsEmptySeries(t *testing.T) {
	eng := NewEngine()
	res, err := eng.GetResourceMetrics(context.Background(), "", "", "us-east-1", "aws_vpc", "vpc-123")
	if err != nil {
		t.Fatalf("expected nil error for unsupported resource type, got %v", err)
	}
	if len(res.Series) != 0 {
		t.Fatalf("expected 0 series, got %d", len(res.Series))
	}
}
