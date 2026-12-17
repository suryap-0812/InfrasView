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
import { useExplorerStore } from '@/store/useExplorerStore';
import { AwsResourceNode } from './AwsResourceNode';

const nodeTypes = { awsResource: AwsResourceNode };

const EDGE_COLORS: Record<string, string> = {
  CONTAINS: '#38bdf8',
  SECURED_BY: '#22d3ee',
  ASSUMES_ROLE: '#fb7185',
  ROUTES_TO: '#a78bfa',
  ATTACHED_TO: '#fbbf24',
  EXPOSES: '#34d399',
  CONNECTS_TO: '#94a3b8',
};

export function InfraCanvas() {
  const {
    activeAccountId,
    activeRegion,
    serviceFilter,
    searchQuery,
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
  const [layouting, setLayouting] = useState(false);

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

    const rfNodes: Node[] = filtered.nodes.map((r) => ({
      id: r.id,
      type: 'awsResource',
      position: { x: 0, y: 0 },
      selected: r.id === selectedResourceId,
      data: { resource: r },
    }));

    const rfEdges: Edge[] = filtered.edges.map((e) => {
      const color = EDGE_COLORS[e.edge_type] || '#64748b';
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
          strokeWidth: highlighted ? 2.5 : 1.5,
          opacity: selectedResourceId && !highlighted ? 0.25 : 0.85,
        },
        labelStyle: { fill: '#a1a1aa', fontSize: 11, fontWeight: 500 },
        labelBgStyle: { fill: '#09090b', fillOpacity: 0.85 },
        markerEnd: { type: MarkerType.ArrowClosed, color },
      };
    });

    setLayouting(true);
    layoutWithELK(rfNodes, rfEdges)
      .then((res) => {
        if (!cancelled) {
          setNodes(res.nodes);
          setEdges(res.edges);
        }
      })
      .finally(() => {
        if (!cancelled) setLayouting(false);
      });

    return () => {
      cancelled = true;
    };
  }, [filtered, selectedResourceId, setNodes, setEdges]);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center bg-zinc-950 text-zinc-400">
        <Loader2 className="mr-2 h-5 w-5 animate-spin text-blue-500" />
        Loading infrastructure graph...
      </div>
    );
  }

  if (isError) {
    return (
      <div className="flex h-full flex-col items-center justify-center bg-zinc-950 p-6 text-center">
        <CloudOff className="mb-3 h-10 w-10 text-rose-400" />
        <h2 className="text-sm font-semibold text-zinc-200">
          Cannot reach Control Plane API
        </h2>
        <p className="mt-1 max-w-md text-xs text-zinc-400">
          {(error as Error).message}. Ensure the Go control-plane is running on{' '}
          <code className="text-zinc-200">localhost:8080</code>.
        </p>
      </div>
    );
  }

  if (filtered.nodes.length === 0) {
    return (
      <div className="flex h-full flex-col items-center justify-center bg-zinc-950 p-6 text-center">
        <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-xl border border-zinc-800 bg-zinc-900 text-blue-400">
          <Sparkles className="h-6 w-6" />
        </div>
        <h2 className="text-base font-semibold text-zinc-100">
          No AWS Resources Discovered Yet
        </h2>
        <p className="mt-1.5 max-w-md text-xs text-zinc-400">
          Connect an AWS account via cross-account IAM Role + ExternalId and run a
          discovery sync to visualize your VPCs, EC2 instances, RDS databases, S3
          buckets, Lambda functions, and IAM relationships.
        </p>
        <button
          onClick={() => setConnectModalOpen(true)}
          className="ui-press mt-4 rounded-md bg-blue-600 px-4 py-2 text-xs font-medium text-white hover:bg-blue-500"
        >
          Connect AWS Account
        </button>
      </div>
    );
  }

  return (
    <div className="relative h-full w-full bg-zinc-950">
      {layouting && (
        <div className="absolute left-4 top-4 z-10 flex items-center gap-1.5 rounded-md border border-zinc-800 bg-zinc-900/90 px-2.5 py-1 text-[11px] text-zinc-300">
          <Loader2 className="h-3 w-3 animate-spin text-blue-400" />
          Auto-layouting graph...
        </div>
      )}
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onNodeClick={(_, node) => setSelectedResourceId(node.id)}
        onPaneClick={() => setSelectedResourceId(null)}
        fitView
        minZoom={0.15}
        maxZoom={2}
      >
        <Background variant={BackgroundVariant.Dots} gap={20} size={1} color="#27272a" />
        <Controls className="!border-zinc-800 !bg-zinc-900" />
        <MiniMap
          className="!border-zinc-800 !bg-zinc-900"
          nodeColor="#3f3f46"
          maskColor="rgba(9, 9, 11, 0.75)"
        />
      </ReactFlow>
    </div>
  );
}
