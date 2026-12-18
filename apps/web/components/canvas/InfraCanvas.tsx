'use client';

import { useEffect, useMemo, useState } from 'react';
import {
  Background,
  BackgroundVariant,
  Controls,
  MarkerType,
  MiniMap,
  ReactFlow,
  useEdgesState,
  useNodesState,
  type Edge,
  type Node,
} from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { useQuery } from '@tanstack/react-query';
import { CloudOff, Loader2, Sparkles } from 'lucide-react';
import { api } from '@/lib/api';
import { layoutWithELK } from '@/lib/elkLayout';
import { buildGroupedTopology } from '@/lib/groupedLayout';
import { useExplorerStore } from '@/store/useExplorerStore';
import { AwsResourceNode } from './AwsResourceNode';
import { GroupZoneNode } from './GroupZoneNode';

const nodeTypes = { awsResource: AwsResourceNode, groupZone: GroupZoneNode };

const EDGE_COLORS: Record<string, string> = {
  CONTAINS: '#38BDF8',
  SECURED_BY: '#FB7185',
  ASSUMES_ROLE: '#FF9900',
  ROUTES_TO: '#A78BFA',
  ATTACHED_TO: '#FBBF24',
  EXPOSES: '#34D399',
  CONNECTS_TO: '#94A3B8',
};

export function InfraCanvas() {
  const {
    activeAccountId,
    activeRegion,
    serviceFilter,
    searchQuery,
    groupedView,
    selectedResourceId,
    setSelectedResourceId,
    setConnectModalOpen,
  } = useExplorerStore();

  const { data, isLoading, isError, error } = useQuery({
    queryKey: ['graph', activeAccountId, activeRegion],
    queryFn: () =>
      api.getGraph({
        accountId: activeAccountId || undefined,
        region: activeRegion || undefined,
      }),
  });

  const [nodes, setNodes, onNodesChange] = useNodesState<Node>([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>([]);
  const [elkBusy, setElkBusy] = useState(false);
  const layouting = !groupedView && elkBusy;

  const filtered = useMemo(() => {
    if (!data) return { nodes: [], edges: [] };
    const q = searchQuery.trim().toLowerCase();
    const matchedNodes = data.nodes.filter((r) => {
      if (serviceFilter !== 'all' && r.service !== serviceFilter) return false;
      if (q) {
        const hay = `${r.name} ${r.native_id} ${r.resource_type} ${r.region}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
    const nodeIds = new Set(matchedNodes.map((n) => n.id));
    const matchedEdges = data.edges.filter(
      (e) => nodeIds.has(e.source_id) && nodeIds.has(e.target_id)
    );
    return { nodes: matchedNodes, edges: matchedEdges };
  }, [data, serviceFilter, searchQuery]);

  useEffect(() => {
    let cancelled = false;

    if (groupedView) {
      const res = buildGroupedTopology(
        filtered.nodes,
        filtered.edges,
        selectedResourceId,
        EDGE_COLORS
      );
      setNodes(res.nodes);
      setEdges(res.edges);
      return;
    }

    const rfNodes: Node[] = filtered.nodes.map((r) => ({
      id: r.id,
      type: 'awsResource',
      position: { x: 0, y: 0 },
      selected: r.id === selectedResourceId,
      data: { resource: r },
    }));

    const rfEdges: Edge[] = filtered.edges.map((e) => {
      const color = EDGE_COLORS[e.edge_type] || '#64748B';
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
        markerEnd: { type: MarkerType.ArrowClosed, color },
      };
    });

    layoutWithELK(rfNodes, rfEdges)
      .then((res) => {
        if (!cancelled) {
          setNodes(res.nodes);
          setEdges(res.edges);
          setElkBusy(false);
        }
      })
      .catch(() => {
        if (!cancelled) setElkBusy(false);
      });

    return () => {
      cancelled = true;
    };
  }, [filtered, groupedView, selectedResourceId, setNodes, setEdges]);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center bg-[#0B111B] text-slate-400">
        <Loader2 className="mr-2 h-5 w-5 animate-spin text-[#FF9900]" />
        Loading infrastructure graph...
      </div>
    );
  }

  if (isError) {
    return (
      <div className="flex h-full flex-col items-center justify-center bg-[#0B111B] p-6 text-center">
        <CloudOff className="mb-3 h-10 w-10 text-rose-400" />
        <h2 className="text-sm font-semibold text-slate-200">
          Cannot reach Control Plane API
        </h2>
        <p className="mt-1 max-w-md text-xs text-slate-400">
          {(error as Error).message}. Ensure the Go control-plane is running on{' '}
          <code className="text-slate-200">localhost:8080</code>.
        </p>
      </div>
    );
  }

  if (filtered.nodes.length === 0) {
    return (
      <div className="flex h-full flex-col items-center justify-center bg-[#0B111B] p-6 text-center">
        <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-xl border border-[#24344D] bg-[#131C2B] text-[#FF9900]">
          <Sparkles className="h-6 w-6" />
        </div>
        <h2 className="text-base font-semibold text-slate-100">
          No AWS Resources Discovered Yet
        </h2>
        <p className="mt-1.5 max-w-md text-xs text-slate-400">
          Connect an AWS account via cross-account IAM Role + ExternalId and run a
          discovery sync to visualize your VPCs, EC2 instances, RDS databases, S3
          buckets, Lambda functions, and IAM relationships.
        </p>
        <button
          onClick={() => setConnectModalOpen(true)}
          className="ui-press mt-4 rounded-md bg-[#FF9900] px-4 py-2 text-xs font-semibold text-slate-950 hover:bg-[#FFB033]"
        >
          Connect AWS Account
        </button>
      </div>
    );
  }

  return (
    <div className="relative h-full w-full bg-[#0B111B]">
      {layouting && (
        <div className="absolute left-4 top-4 z-10 flex items-center gap-1.5 rounded-md border border-[#24344D] bg-[#131C2B]/90 px-2.5 py-1 text-[11px] text-slate-300">
          <Loader2 className="h-3 w-3 animate-spin text-[#FF9900]" />
          Auto-layouting graph...
        </div>
      )}
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onNodeClick={(_, node) => {
          if (node.type === 'awsResource') {
            setSelectedResourceId(node.id);
          }
        }}
        onPaneClick={() => setSelectedResourceId(null)}
        fitView
        minZoom={0.15}
        maxZoom={2}
      >
        <Background variant={BackgroundVariant.Dots} gap={22} size={1} color="#1E2D42" />
        <Controls className="!border-[#24344D] !bg-[#131C2B]" />
        <MiniMap
          className="!border-[#24344D] !bg-[#0F172A]"
          nodeColor={(n) => (n.type === 'groupZone' ? '#1E2D42' : '#38BDF8')}
          maskColor="rgba(11, 17, 27, 0.78)"
        />
      </ReactFlow>
    </div>
  );
}
