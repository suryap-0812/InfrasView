import type { Edge, Node } from '@xyflow/react';
import type { CloudEdge, CloudResource } from '@/lib/types';

const NODE_W = 250;
const NODE_H = 88;
const GAP_X = 40;
const GAP_Y = 24;
const ZONE_PAD_X = 28;
const ZONE_HEADER_H = 54;
const ZONE_PAD_BOTTOM = 24;

export function buildGroupedTopology(
  resources: CloudResource[],
  edges: CloudEdge[],
  selectedResourceId: string | null,
  edgeColors: Record<string, string>
): { nodes: Node[]; edges: Edge[] } {
  const rfNodes: Node[] = [];
  const resById = new Map(resources.map((r) => [r.id, r]));

  // Map each resource to its VPC ID if applicable
  const vpcByNative = new Map<string, CloudResource>();
  for (const r of resources) {
    if (r.resource_type === 'aws_vpc') {
      vpcByNative.set(r.native_id, r);
    }
  }

  // Propagate VPC membership along CONTAINS edges
  const resourceVpc = new Map<string, string>();
  for (const r of resources) {
    if (r.resource_type === 'aws_vpc') {
      resourceVpc.set(r.id, r.id);
    } else {
      const vpcNative = r.attributes?.vpc_id as string | undefined;
      if (vpcNative && vpcByNative.has(vpcNative)) {
        resourceVpc.set(r.id, vpcByNative.get(vpcNative)!.id);
      }
    }
  }

  // 2 passes for subnet -> ec2/rds/lambda/elb containment
  for (let pass = 0; pass < 2; pass++) {
    for (const e of edges) {
      if (e.edge_type === 'CONTAINS' && resourceVpc.has(e.source_id)) {
        if (!resourceVpc.has(e.target_id)) {
          resourceVpc.set(e.target_id, resourceVpc.get(e.source_id)!);
        }
      }
      if (e.edge_type === 'SECURED_BY' && resourceVpc.has(e.target_id)) {
        if (!resourceVpc.has(e.source_id)) {
          resourceVpc.set(e.source_id, resourceVpc.get(e.target_id)!);
        }
      }
    }
  }

  const globalResources: CloudResource[] = [];
  const vpcBuckets = new Map<string, CloudResource[]>();
  const standaloneRegional: CloudResource[] = [];

  for (const r of resources) {
    const vpcId = resourceVpc.get(r.id);
    if (vpcId && resById.has(vpcId)) {
      const list = vpcBuckets.get(vpcId) || [];
      list.push(r);
      vpcBuckets.set(vpcId, list);
    } else if (r.service === 'iam' || r.service === 's3' || r.region === 'global') {
      globalResources.push(r);
    } else {
      standaloneRegional.push(r);
    }
  }

  let cursorY = 24;

  // 1. Global / IAM & Storage Zone
  if (globalResources.length > 0) {
    const cols = Math.min(4, Math.max(1, globalResources.length));
    const rows = Math.ceil(globalResources.length / cols);
    const zoneW = ZONE_PAD_X * 2 + cols * NODE_W + (cols - 1) * GAP_X;
    const zoneH = ZONE_HEADER_H + rows * NODE_H + (rows - 1) * GAP_Y + ZONE_PAD_BOTTOM;
    const zoneId = 'zone-global';

    rfNodes.push({
      id: zoneId,
      type: 'groupZone',
      position: { x: 24, y: cursorY },
      style: { width: zoneW, height: zoneH },
      selectable: false,
      zIndex: -1,
      data: {
        variant: 'global',
        title: 'Global / IAM & Storage',
        count: globalResources.length,
      },
    });

    globalResources.forEach((r, idx) => {
      const col = idx % cols;
      const row = Math.floor(idx / cols);
      rfNodes.push({
        id: r.id,
        type: 'awsResource',
        parentId: zoneId,
        extent: 'parent',
        position: {
          x: ZONE_PAD_X + col * (NODE_W + GAP_X),
          y: ZONE_HEADER_H + row * (NODE_H + GAP_Y),
        },
        selected: r.id === selectedResourceId,
        data: { resource: r },
      });
    });

    cursorY += zoneH + 36;
  }

  // 2. VPC Zones (laid out cleanly in columns: VPC -> Subnets/SGs -> Compute/Data)
  let vpcX = 24;
  let maxVpcH = 0;

  for (const [vpcId, items] of vpcBuckets.entries()) {
    const vpcNode = resById.get(vpcId)!;
    const col0 = [vpcNode];
    const col1 = items.filter(
      (r) =>
        r.id !== vpcId &&
        (r.resource_type === 'aws_subnet' || r.resource_type === 'aws_security_group')
    );
    const col2 = items.filter(
      (r) =>
        r.id !== vpcId &&
        r.resource_type !== 'aws_subnet' &&
        r.resource_type !== 'aws_security_group'
    );

    const columns = [col0, col1, col2].filter((c) => c.length > 0);
    const maxRows = Math.max(...columns.map((c) => c.length), 1);
    const zoneW = ZONE_PAD_X * 2 + columns.length * NODE_W + (columns.length - 1) * (GAP_X + 24);
    const zoneH = ZONE_HEADER_H + maxRows * NODE_H + (maxRows - 1) * GAP_Y + ZONE_PAD_BOTTOM;
    const zoneId = `zone-vpc-${vpcId}`;

    rfNodes.push({
      id: zoneId,
      type: 'groupZone',
      position: { x: vpcX, y: cursorY },
      style: { width: zoneW, height: zoneH },
      selectable: false,
      zIndex: -1,
      data: {
        variant: 'vpc',
        title: `VPC: ${vpcNode.name || vpcNode.native_id}`,
        subtitle: (vpcNode.attributes?.cidr_block as string) || vpcNode.region,
        count: items.length,
      },
    });

    columns.forEach((colItems, cIdx) => {
      colItems.forEach((r, rIdx) => {
        rfNodes.push({
          id: r.id,
          type: 'awsResource',
          parentId: zoneId,
          extent: 'parent',
          position: {
            x: ZONE_PAD_X + cIdx * (NODE_W + GAP_X + 24),
            y: ZONE_HEADER_H + rIdx * (NODE_H + GAP_Y),
          },
          selected: r.id === selectedResourceId,
          data: { resource: r },
        });
      });
    });

    vpcX += zoneW + 40;
    if (zoneH > maxVpcH) maxVpcH = zoneH;
  }

  if (maxVpcH > 0) {
    cursorY += maxVpcH + 36;
  }

  // 3. Standalone Regional Resources
  standaloneRegional.forEach((r, idx) => {
    rfNodes.push({
      id: r.id,
      type: 'awsResource',
      position: {
        x: 24 + (idx % 4) * (NODE_W + GAP_X),
        y: cursorY + Math.floor(idx / 4) * (NODE_H + GAP_Y),
      },
      selected: r.id === selectedResourceId,
      data: { resource: r },
    });
  });

  const rfEdges: Edge[] = edges.map((e) => {
    const color = edgeColors[e.edge_type] || '#64748B';
    const highlighted =
      selectedResourceId &&
      (e.source_id === selectedResourceId || e.target_id === selectedResourceId);
    return {
      id: e.id,
      source: e.source_id,
      target: e.target_id,
      label: e.edge_type,
      animated: Boolean(highlighted),
      style: {
        stroke: color,
        strokeWidth: highlighted ? 2.4 : 1.4,
        opacity: selectedResourceId && !highlighted ? 0.22 : 0.85,
      },
      labelStyle: { fill: '#cbd5e1', fontSize: 11, fontWeight: 500 },
      labelBgStyle: { fill: '#0B111B', fillOpacity: 0.9 },
      labelBgPadding: [6, 3] as [number, number],
      labelBgBorderRadius: 4,
      markerEnd: { type: 'arrowclosed' as never, color },
    };
  });

  return { nodes: rfNodes, edges: rfEdges };
}
