package scanner

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	cttypes "github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	cetypes "github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
	stsauth "github.com/infraview/cloud-platform/services/discovery-engine/internal/sts"
)

type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

type MetricSeries struct {
	Name   string        `json:"name"`
	Label  string        `json:"label"`
	Unit   string        `json:"unit"`
	Points []MetricPoint `json:"points"`
}

type ResourceMetrics struct {
	ResourceType  string         `json:"resource_type"`
	NativeID      string         `json:"native_id"`
	Region        string         `json:"region"`
	PeriodSeconds int32          `json:"period_seconds"`
	Series        []MetricSeries `json:"series"`
}

type ServiceCost struct {
	Service string  `json:"service"`
	Amount  float64 `json:"amount"`
	Unit    string  `json:"unit"`
}

type DailyCost struct {
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
	Unit   string  `json:"unit"`
}

type CostSummary struct {
	Currency  string        `json:"currency"`
	TotalCost float64       `json:"total_cost"`
	StartDate string        `json:"start_date"`
	EndDate   string        `json:"end_date"`
	Services  []ServiceCost `json:"services"`
	Daily     []DailyCost   `json:"daily"`
}

type CloudTrailEvent struct {
	EventID     string    `json:"event_id"`
	EventName   string    `json:"event_name"`
	EventTime   time.Time `json:"event_time"`
	Username    string    `json:"username"`
	EventSource string    `json:"event_source"`
	ReadOnly    string    `json:"read_only,omitempty"`
}

type metricSpec struct {
	ID    string
	Name  string
	Label string
	Unit  string
	Stat  string
}

func metricSpecsForResource(resourceType string) (namespace string, dimName string, specs []metricSpec) {
	switch resourceType {
	case "aws_instance":
		return "AWS/EC2", "InstanceId", []metricSpec{
			{ID: "m_cpu", Name: "CPUUtilization", Label: "CPU Utilization (%)", Unit: "Percent", Stat: "Average"},
			{ID: "m_net_in", Name: "NetworkIn", Label: "Network In (Bytes)", Unit: "Bytes", Stat: "Sum"},
			{ID: "m_net_out", Name: "NetworkOut", Label: "Network Out (Bytes)", Unit: "Bytes", Stat: "Sum"},
		}
	case "aws_db_instance":
		return "AWS/RDS", "DBInstanceIdentifier", []metricSpec{
			{ID: "m_cpu", Name: "CPUUtilization", Label: "CPU Utilization (%)", Unit: "Percent", Stat: "Average"},
			{ID: "m_mem", Name: "FreeableMemory", Label: "Freeable Memory (Bytes)", Unit: "Bytes", Stat: "Average"},
			{ID: "m_conn", Name: "DatabaseConnections", Label: "DB Connections", Unit: "Count", Stat: "Average"},
		}
	case "aws_lambda_function":
		return "AWS/Lambda", "FunctionName", []metricSpec{
			{ID: "m_inv", Name: "Invocations", Label: "Invocations", Unit: "Count", Stat: "Sum"},
			{ID: "m_err", Name: "Errors", Label: "Errors", Unit: "Count", Stat: "Sum"},
			{ID: "m_dur", Name: "Duration", Label: "Duration (ms)", Unit: "Milliseconds", Stat: "Average"},
		}
	default:
		return "", "", nil
	}
}

// GetResourceMetrics fetches read-only CloudWatch metrics for EC2, RDS, or Lambda resources.
func (e *Engine) GetResourceMetrics(ctx context.Context, roleARN, externalID, region, resourceType, nativeID string) (*ResourceMetrics, error) {
	if region == "" || region == "global" {
		region = "us-east-1"
	}
	const period int32 = 300
	out := &ResourceMetrics{
		ResourceType:  resourceType,
		NativeID:      nativeID,
		Region:        region,
		PeriodSeconds: period,
		Series:        []MetricSeries{},
	}

	ns, dimName, specs := metricSpecsForResource(resourceType)
	if len(specs) == 0 {
		return out, nil
	}

	cfg, err := stsauth.AssumeRoleConfig(ctx, roleARN, externalID, region)
	if err != nil {
		return nil, err
	}

	cw := cloudwatch.NewFromConfig(cfg)
	end := time.Now().UTC()
	start := end.Add(-3 * time.Hour)

	queries := make([]cwtypes.MetricDataQuery, 0, len(specs))
	specByID := make(map[string]metricSpec, len(specs))
	for _, sp := range specs {
		specByID[sp.ID] = sp
		queries = append(queries, cwtypes.MetricDataQuery{
			Id: aws.String(sp.ID),
			MetricStat: &cwtypes.MetricStat{
				Metric: &cwtypes.Metric{
					Namespace:  aws.String(ns),
					MetricName: aws.String(sp.Name),
					Dimensions: []cwtypes.Dimension{
						{Name: aws.String(dimName), Value: aws.String(nativeID)},
					},
				},
				Period: aws.Int32(period),
				Stat:   aws.String(sp.Stat),
			},
			ReturnData: aws.Bool(true),
		})
	}

	resp, err := cw.GetMetricData(ctx, &cloudwatch.GetMetricDataInput{
		StartTime:         aws.Time(start),
		EndTime:           aws.Time(end),
		MetricDataQueries: queries,
		ScanBy:            cwtypes.ScanByTimestampAscending,
	})
	if err != nil {
		return nil, fmt.Errorf("cloudwatch GetMetricData: %w", err)
	}

	for _, r := range resp.MetricDataResults {
		id := aws.ToString(r.Id)
		sp := specByID[id]
		points := make([]MetricPoint, 0, len(r.Timestamps))
		for i := range r.Timestamps {
			if i < len(r.Values) {
				points = append(points, MetricPoint{
					Timestamp: r.Timestamps[i].UTC(),
					Value:     r.Values[i],
				})
			}
		}
		out.Series = append(out.Series, MetricSeries{
			Name:   sp.Name,
			Label:  sp.Label,
			Unit:   sp.Unit,
			Points: points,
		})
	}
	return out, nil
}

// GetAccountCost fetches read-only AWS Cost Explorer spend grouped by service over the last N days.
func (e *Engine) GetAccountCost(ctx context.Context, roleARN, externalID string, days int) (*CostSummary, error) {
	if days <= 0 {
		days = 30
	}
	if days > 90 {
		days = 90
	}

	cfg, err := stsauth.AssumeRoleConfig(ctx, roleARN, externalID, "us-east-1")
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	endDate := now.Format("2006-01-02")
	startDate := now.AddDate(0, 0, -days).Format("2006-01-02")

	ce := costexplorer.NewFromConfig(cfg)
	resp, err := ce.GetCostAndUsage(ctx, &costexplorer.GetCostAndUsageInput{
		TimePeriod: &cetypes.DateInterval{
			Start: aws.String(startDate),
			End:   aws.String(endDate),
		},
		Granularity: cetypes.GranularityDaily,
		Metrics:     []string{"UnblendedCost"},
		GroupBy: []cetypes.GroupDefinition{
			{Type: cetypes.GroupDefinitionTypeDimension, Key: aws.String("SERVICE")},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("costexplorer GetCostAndUsage: %w", err)
	}

	currency := "USD"
	totalCost := 0.0
	serviceTotals := make(map[string]float64)
	daily := make([]DailyCost, 0, len(resp.ResultsByTime))

	for _, day := range resp.ResultsByTime {
		daySum := 0.0
		for _, grp := range day.Groups {
			svc := "Other"
			if len(grp.Keys) > 0 && grp.Keys[0] != "" {
				svc = grp.Keys[0]
			}
			if metric, ok := grp.Metrics["UnblendedCost"]; ok {
				if u := aws.ToString(metric.Unit); u != "" {
					currency = u
				}
				if val, err := strconv.ParseFloat(aws.ToString(metric.Amount), 64); err == nil {
					daySum += val
					serviceTotals[svc] += val
				}
			}
		}
		totalCost += daySum
		dateStr := ""
		if day.TimePeriod != nil {
			dateStr = aws.ToString(day.TimePeriod.Start)
		}
		daily = append(daily, DailyCost{
			Date:   dateStr,
			Amount: daySum,
			Unit:   currency,
		})
	}

	services := make([]ServiceCost, 0, len(serviceTotals))
	for svc, amt := range serviceTotals {
		if amt <= 0.0001 {
			continue
		}
		services = append(services, ServiceCost{
			Service: svc,
			Amount:  amt,
			Unit:    currency,
		})
	}
	sort.Slice(services, func(i, j int) bool {
		return services[i].Amount > services[j].Amount
	})

	return &CostSummary{
		Currency:  currency,
		TotalCost: totalCost,
		StartDate: startDate,
		EndDate:   endDate,
		Services:  services,
		Daily:     daily,
	}, nil
}

// LookupResourceHistory fetches recent read-only CloudTrail events for a resource native ID.
func (e *Engine) LookupResourceHistory(ctx context.Context, roleARN, externalID, region, nativeID string, limit int) ([]CloudTrailEvent, error) {
	if region == "" || region == "global" {
		region = "us-east-1"
	}
	if limit <= 0 || limit > 50 {
		limit = 25
	}

	cfg, err := stsauth.AssumeRoleConfig(ctx, roleARN, externalID, region)
	if err != nil {
		return nil, err
	}

	ct := cloudtrail.NewFromConfig(cfg)
	resp, err := ct.LookupEvents(ctx, &cloudtrail.LookupEventsInput{
		LookupAttributes: []cttypes.LookupAttribute{
			{
				AttributeKey:   cttypes.LookupAttributeKeyResourceName,
				AttributeValue: aws.String(nativeID),
			},
		},
		MaxResults: aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, fmt.Errorf("cloudtrail LookupEvents: %w", err)
	}

	events := make([]CloudTrailEvent, 0, len(resp.Events))
	for _, ev := range resp.Events {
		events = append(events, CloudTrailEvent{
			EventID:     aws.ToString(ev.EventId),
			EventName:   aws.ToString(ev.EventName),
			EventTime:   aws.ToTime(ev.EventTime).UTC(),
			Username:    aws.ToString(ev.Username),
			EventSource: strings.TrimSuffix(aws.ToString(ev.EventSource), ".amazonaws.com"),
			ReadOnly:    aws.ToString(ev.ReadOnly),
		})
	}
	return events, nil
}
