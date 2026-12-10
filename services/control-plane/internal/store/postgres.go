package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type AWSAccount struct {
	ID                  string     `json:"id"`
	AWSAccountID        string     `json:"aws_account_id"`
	Alias               string     `json:"alias"`
	ReadRoleARN         string     `json:"read_role_arn"`
	WriteRoleARN        *string    `json:"write_role_arn,omitempty"`
	ExternalIDHash      string     `json:"-"`
	ExternalIDEncrypted string     `json:"-"`
	EnabledRegions      []string   `json:"enabled_regions"`
	Status              string     `json:"status"`
	LastError           *string    `json:"last_error,omitempty"`
	LastValidatedAt     *time.Time `json:"last_validated_at,omitempty"`
	LastSyncedAt        *time.Time `json:"last_synced_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

type Resource struct {
	ID             string            `json:"id"`
	AccountID      string            `json:"account_id"`
	Region         string            `json:"region"`
	Service        string            `json:"service"`
	ResourceType   string            `json:"resource_type"`
	NativeID       string            `json:"native_id"`
	ARN            *string           `json:"arn,omitempty"`
	Name           string            `json:"name"`
	OwnershipState string            `json:"ownership_state"`
	Status         string            `json:"status"`
	Attributes     map[string]any    `json:"attributes"`
	Tags           map[string]string `json:"tags"`
	ConfigHash     string            `json:"config_hash"`
	LastSyncedAt   time.Time         `json:"last_synced_at"`
}

type ResourceEdge struct {
	ID         string         `json:"id"`
	AccountID  string         `json:"account_id"`
	SourceID   string         `json:"source_id"`
	TargetID   string         `json:"target_id"`
	EdgeType   string         `json:"edge_type"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	LastSeenAt time.Time      `json:"last_seen_at"`
}

type AuditLogEntry struct {
	ID            string         `json:"id"`
	CorrelationID string         `json:"correlation_id"`
	ActorType     string         `json:"actor_type"`
	ActorID       string         `json:"actor_id"`
	Action        string         `json:"action"`
	TargetType    string         `json:"target_type,omitempty"`
	TargetID      string         `json:"target_id,omitempty"`
	Decision      string         `json:"decision"`
	Details       map[string]any `json:"details,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
}

func (s *Store) CreateAccount(ctx context.Context, acc *AWSAccount) error {
	now := time.Now().UTC()
	err := s.pool.QueryRow(ctx, `
		INSERT INTO aws_accounts (
			aws_account_id, alias, read_role_arn, write_role_arn,
			external_id_hash, external_id_encrypted, enabled_regions,
			status, last_validated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, 'connected', $8)
		ON CONFLICT (aws_account_id) DO UPDATE SET
			alias = EXCLUDED.alias,
			read_role_arn = EXCLUDED.read_role_arn,
			write_role_arn = EXCLUDED.write_role_arn,
			external_id_hash = EXCLUDED.external_id_hash,
			external_id_encrypted = EXCLUDED.external_id_encrypted,
			enabled_regions = EXCLUDED.enabled_regions,
			status = 'connected',
			last_error = NULL,
			last_validated_at = EXCLUDED.last_validated_at,
			updated_at = NOW()
		RETURNING id, created_at
	`, acc.AWSAccountID, acc.Alias, acc.ReadRoleARN, acc.WriteRoleARN,
		acc.ExternalIDHash, acc.ExternalIDEncrypted, acc.EnabledRegions, now,
	).Scan(&acc.ID, &acc.CreatedAt)
	if err != nil {
		return err
	}
	acc.Status = "connected"
	acc.LastValidatedAt = &now
	return nil
}

func (s *Store) ListAccounts(ctx context.Context) ([]AWSAccount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, aws_account_id, alias, read_role_arn, write_role_arn,
		       enabled_regions, status, last_error, last_validated_at, last_synced_at, created_at
		FROM aws_accounts
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []AWSAccount
	for rows.Next() {
		var a AWSAccount
		if err := rows.Scan(
			&a.ID, &a.AWSAccountID, &a.Alias, &a.ReadRoleARN, &a.WriteRoleARN,
			&a.EnabledRegions, &a.Status, &a.LastError, &a.LastValidatedAt, &a.LastSyncedAt, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) GetAccount(ctx context.Context, id string) (*AWSAccount, error) {
	var a AWSAccount
	err := s.pool.QueryRow(ctx, `
		SELECT id, aws_account_id, alias, read_role_arn, write_role_arn,
		       external_id_hash, external_id_encrypted, enabled_regions, status,
		       last_error, last_validated_at, last_synced_at, created_at
		FROM aws_accounts WHERE id = $1
	`, id).Scan(
		&a.ID, &a.AWSAccountID, &a.Alias, &a.ReadRoleARN, &a.WriteRoleARN,
		&a.ExternalIDHash, &a.ExternalIDEncrypted, &a.EnabledRegions, &a.Status,
		&a.LastError, &a.LastValidatedAt, &a.LastSyncedAt, &a.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) DeleteAccount(ctx context.Context, id string) error {
	ct, err := s.pool.Exec(ctx, `DELETE FROM aws_accounts WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("account not found")
	}
	return nil
}

func (s *Store) UpdateAccountWriteRole(ctx context.Context, id, writeRoleARN string) (*AWSAccount, error) {
	_, err := s.pool.Exec(ctx, `
		UPDATE aws_accounts SET write_role_arn = NULLIF($2, ''), updated_at = NOW()
		WHERE id = $1
	`, id, writeRoleARN)
	if err != nil {
		return nil, err
	}
	return s.GetAccount(ctx, id)
}

type SyncStats struct {
	ResourcesUpserted int `json:"resources_upserted"`
	ResourcesDeleted  int `json:"resources_deleted"`
	EdgesUpserted     int `json:"edges_upserted"`
}

// ReconcileDiscovery persists normalized resources & edges and soft-deletes missing resources.
func (s *Store) ReconcileDiscovery(ctx context.Context, accountUUID string, res *cloudschema.DiscoveryResult) (*SyncStats, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	stats := &SyncStats{}
	syncTime := res.SyncedAt
	if syncTime.IsZero() {
		syncTime = time.Now().UTC()
	}

	type resKey struct {
		Region       string
		ResourceType string
		NativeID     string
	}
	idMap := make(map[resKey]string, len(res.Resources))

	for _, r := range res.Resources {
		attrsJSON, _ := json.Marshal(r.Attributes)
		tagsJSON, _ := json.Marshal(r.Tags)
		var arnPtr *string
		if r.ARN != "" {
			arn := r.ARN
			arnPtr = &arn
		}

		var dbID string
		err := tx.QueryRow(ctx, `
			INSERT INTO resources (
				account_id, region, service, resource_type, native_id, arn,
				name, ownership_state, status, attributes, tags, config_hash, last_synced_at, deleted_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, 'discovered', $8, $9, $10, $11, $12, NULL)
			ON CONFLICT (account_id, region, resource_type, native_id) DO UPDATE SET
				arn = COALESCE(EXCLUDED.arn, resources.arn),
				name = EXCLUDED.name,
				status = EXCLUDED.status,
				attributes = EXCLUDED.attributes,
				tags = EXCLUDED.tags,
				ownership_state = CASE
					WHEN resources.ownership_state = 'managed' AND resources.config_hash <> EXCLUDED.config_hash THEN 'drifted'
					ELSE resources.ownership_state
				END,
				config_hash = EXCLUDED.config_hash,
				last_synced_at = EXCLUDED.last_synced_at,
				deleted_at = NULL,
				updated_at = NOW()
			RETURNING id
		`, accountUUID, r.Region, r.Service, r.ResourceType, r.NativeID, arnPtr,
			r.Name, r.Status, attrsJSON, tagsJSON, r.ConfigHash, syncTime,
		).Scan(&dbID)
		if err != nil {
			return nil, fmt.Errorf("upsert resource %s/%s: %w", r.ResourceType, r.NativeID, err)
		}
		idMap[resKey{r.Region, r.ResourceType, r.NativeID}] = dbID
		stats.ResourcesUpserted++
	}

	// Soft-delete resources in scanned regions (+ global) that were not seen in this sync.
	scannedRegions := append([]string{"global"}, res.Regions...)
	ct, err := tx.Exec(ctx, `
		UPDATE resources
		SET deleted_at = $1, updated_at = NOW()
		WHERE account_id = $2
		  AND region = ANY($3)
		  AND deleted_at IS NULL
		  AND last_synced_at < $1
	`, syncTime, accountUUID, scannedRegions)
	if err != nil {
		return nil, fmt.Errorf("soft delete stale resources: %w", err)
	}
	stats.ResourcesDeleted = int(ct.RowsAffected())

	// Upsert edges where both endpoints exist in idMap.
	for _, e := range res.Edges {
		srcID, ok1 := idMap[resKey{e.SourceRegion, e.SourceResourceType, e.SourceNativeID}]
		dstID, ok2 := idMap[resKey{e.TargetRegion, e.TargetResourceType, e.TargetNativeID}]
		if !ok1 || !ok2 {
			continue
		}
		metaJSON, _ := json.Marshal(e.Metadata)
		_, err := tx.Exec(ctx, `
			INSERT INTO resource_edges (account_id, source_id, target_id, edge_type, metadata, last_seen_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (source_id, target_id, edge_type) DO UPDATE SET
				metadata = EXCLUDED.metadata,
				last_seen_at = EXCLUDED.last_seen_at
		`, accountUUID, srcID, dstID, string(e.EdgeType), metaJSON, syncTime)
		if err != nil {
			return nil, fmt.Errorf("upsert edge %s->%s: %w", srcID, dstID, err)
		}
		stats.EdgesUpserted++
	}

	// Prune edges not seen in this sync for this account.
	if _, err := tx.Exec(ctx, `
		DELETE FROM resource_edges WHERE account_id = $1 AND last_seen_at < $2
	`, accountUUID, syncTime); err != nil {
		return nil, fmt.Errorf("prune stale edges: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE aws_accounts SET last_synced_at = $1, status = 'connected', last_error = NULL, updated_at = NOW()
		WHERE id = $2
	`, syncTime, accountUUID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return stats, nil
}

type ResourceFilter struct {
	AccountID      string
	Region         string
	Service        string
	OwnershipState string
	Query          string
}

func (s *Store) ListResources(ctx context.Context, f ResourceFilter) ([]Resource, error) {
	var conds []string
	var args []any
	conds = append(conds, "deleted_at IS NULL")

	add := func(clause string, val string) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(clause, len(args)))
	}

	if f.AccountID != "" {
		add("account_id = $%d", f.AccountID)
	}
	if f.Region != "" {
		add("region = $%d", f.Region)
	}
	if f.Service != "" {
		add("service = $%d", f.Service)
	}
	if f.OwnershipState != "" {
		add("ownership_state = $%d", f.OwnershipState)
	}
	if f.Query != "" {
		args = append(args, "%"+f.Query+"%")
		n := len(args)
		conds = append(conds, fmt.Sprintf("(name ILIKE $%d OR native_id ILIKE $%d OR resource_type ILIKE $%d)", n, n, n))
	}

	query := fmt.Sprintf(`
		SELECT id, account_id, region, service, resource_type, native_id, arn,
		       name, ownership_state, status, attributes, tags, config_hash, last_synced_at
		FROM resources
		WHERE %s
		ORDER BY service, name
		LIMIT 500
	`, strings.Join(conds, " AND "))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Resource
	for rows.Next() {
		var r Resource
		var attrsRaw, tagsRaw []byte
		if err := rows.Scan(
			&r.ID, &r.AccountID, &r.Region, &r.Service, &r.ResourceType, &r.NativeID, &r.ARN,
			&r.Name, &r.OwnershipState, &r.Status, &attrsRaw, &tagsRaw, &r.ConfigHash, &r.LastSyncedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(attrsRaw, &r.Attributes)
		_ = json.Unmarshal(tagsRaw, &r.Tags)
		out = append(out, r)
	}
	return out, rows.Err()
}

type ResourceDetail struct {
	Resource
	Edges []ResourceEdge `json:"edges"`
}

func (s *Store) GetResourceDetail(ctx context.Context, id string) (*ResourceDetail, error) {
	var r Resource
	var attrsRaw, tagsRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, account_id, region, service, resource_type, native_id, arn,
		       name, ownership_state, status, attributes, tags, config_hash, last_synced_at
		FROM resources WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(
		&r.ID, &r.AccountID, &r.Region, &r.Service, &r.ResourceType, &r.NativeID, &r.ARN,
		&r.Name, &r.OwnershipState, &r.Status, &attrsRaw, &tagsRaw, &r.ConfigHash, &r.LastSyncedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(attrsRaw, &r.Attributes)
	_ = json.Unmarshal(tagsRaw, &r.Tags)

	rows, err := s.pool.Query(ctx, `
		SELECT id, account_id, source_id, target_id, edge_type, metadata, last_seen_at
		FROM resource_edges
		WHERE source_id = $1 OR target_id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	edges := []ResourceEdge{}
	for rows.Next() {
		var e ResourceEdge
		var metaRaw []byte
		if err := rows.Scan(&e.ID, &e.AccountID, &e.SourceID, &e.TargetID, &e.EdgeType, &metaRaw, &e.LastSeenAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(metaRaw, &e.Metadata)
		edges = append(edges, e)
	}
	return &ResourceDetail{Resource: r, Edges: edges}, rows.Err()
}

type GraphPayload struct {
	Nodes []Resource     `json:"nodes"`
	Edges []ResourceEdge `json:"edges"`
}

func (s *Store) GetGraph(ctx context.Context, accountID, region string) (*GraphPayload, error) {
	nodes, err := s.ListResources(ctx, ResourceFilter{AccountID: accountID, Region: region})
	if err != nil {
		return nil, err
	}

	nodeSet := make(map[string]struct{}, len(nodes))
	for _, n := range nodes {
		nodeSet[n.ID] = struct{}{}
	}

	var conds []string
	var args []any
	if accountID != "" {
		args = append(args, accountID)
		conds = append(conds, fmt.Sprintf("account_id = $%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, account_id, source_id, target_id, edge_type, metadata, last_seen_at
		FROM resource_edges `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	edges := []ResourceEdge{}
	for rows.Next() {
		var e ResourceEdge
		var metaRaw []byte
		if err := rows.Scan(&e.ID, &e.AccountID, &e.SourceID, &e.TargetID, &e.EdgeType, &metaRaw, &e.LastSeenAt); err != nil {
			return nil, err
		}
		if _, ok1 := nodeSet[e.SourceID]; !ok1 {
			continue
		}
		if _, ok2 := nodeSet[e.TargetID]; !ok2 {
			continue
		}
		_ = json.Unmarshal(metaRaw, &e.Metadata)
		edges = append(edges, e)
	}
	return &GraphPayload{Nodes: nodes, Edges: edges}, rows.Err()
}

func (s *Store) WriteAuditLog(ctx context.Context, entry AuditLogEntry) error {
	detailsJSON, _ := json.Marshal(entry.Details)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO audit_logs (correlation_id, actor_type, actor_id, action, target_type, target_id, decision, details)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, entry.CorrelationID, entry.ActorType, entry.ActorID, entry.Action, entry.TargetType, entry.TargetID, entry.Decision, detailsJSON)
	return err
}

func (s *Store) ListAuditLogs(ctx context.Context, limit int) ([]AuditLogEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, correlation_id, actor_type, actor_id, action, COALESCE(target_type,''), COALESCE(target_id,''), decision, details, created_at
		FROM audit_logs
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []AuditLogEntry
	for rows.Next() {
		var e AuditLogEntry
		var raw []byte
		if err := rows.Scan(&e.ID, &e.CorrelationID, &e.ActorType, &e.ActorID, &e.Action, &e.TargetType, &e.TargetID, &e.Decision, &raw, &e.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &e.Details)
		out = append(out, e)
	}
	return out, rows.Err()
}
