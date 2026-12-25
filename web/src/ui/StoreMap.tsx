import { ReactFlow, ReactFlowProvider, useNodesState, useReactFlow, useViewportStore, ViewportPortal, type Node, type NodeProps } from '@xyflow/react'
import '@xyflow/react/dist/base.css'
import { memo, useEffect, useMemo, useState, type CSSProperties } from 'react'
import { department, t } from '../i18n'
import { bayTitle, crateTitle, dropAt, endCap, rectOf, targetRect, tile, wholeOf, type Bay, type Block, type Piece, type Plan, type Rect, type Target } from '../screens/plan'
import { colourOf } from './Jar'

// The only module that knows React Flow (ADR 0021). What a drop means is decided in plan.ts.

type BlockNode = Node<{ block: Block }, 'block'>
type BayNode = Node<{ bay: Bay }, 'bay'>
type LidNode = Node<{ name: string; colour: string; faded: boolean }, 'lid'>
type MapNode = BlockNode | BayNode | LidNode

export interface StoreMapProps {
  plan: Plan
  /** A new value puts every piece back at its place. */
  version: number
  movable: boolean
  selected: Piece | null
  /** A new value brings the selected piece into view, or the whole shop without selection. */
  look: number
  onSelect: (piece: Piece | null) => void
  onDrop: (piece: Piece, target: Target) => void
}

/** The IDs of the server are unique in a kind only. */
const nodeId = (piece: Piece) => `${piece.kind}/${piece.id}`
const pieceOf = (id: string): Piece => {
  const at = id.indexOf('/')
  return { kind: id.slice(0, at) as Piece['kind'], id: id.slice(at + 1) }
}

function nodesOf(plan: Plan): MapNode[] {
  return plan.blocks.flatMap((block): MapNode[] => {
    const id = nodeId({ kind: block.kind, id: block.id })
    const { x, y, width, height } = block
    return [
      { id, type: 'block', position: { x, y }, width, height, data: { block } },
      ...block.bays.flatMap((bay): MapNode[] => {
        const bayId = nodeId({ kind: 'family', id: bay.shelf.item.id })
        const { name } = bay.shelf.item
        return [
          { id: bayId, type: 'bay', parentId: id, position: { x: bay.x, y: bay.y }, width: bay.width, height: bay.height, data: { bay } },
          ...bay.lids.map((lid): LidNode => ({
            id: nodeId({ kind: 'product', id: lid.product.id }), type: 'lid', parentId: bayId, position: { x: lid.x, y: lid.y }, ...tile,
            data: { name: lid.product.name, colour: colourOf(name) ?? '', faded: bay.shelf.status === 'forgotten' },
          })),
        ]
      }),
    ]
  })
}

/** From afar, only the aisles have a name; then the families, then the products. */
const levelOf = (zoom: number) => (zoom < 0.5 ? 'far' : zoom < 0.85 ? 'middle' : 'near')

const BlockView = memo(function BlockView({ data: { block } }: NodeProps<BlockNode>) {
  const aisle = block.kind === 'aisle'
  const name = department(aisle ? block.aisle.name : block.department)
  return (
    <div title={name} className={`relative size-full rounded-2xl ${aisle ? 'bg-surface shadow-[0_6px_0_var(--color-border)] ring-4 ring-primary' : 'bg-muted/60 outline-2 outline-dashed outline-text-muted/50'}`}>
      {aisle ? (
        <span style={{ width: endCap }} className="absolute inset-y-0 left-0 flex items-center justify-center overflow-hidden rounded-l-xl bg-primary py-2 text-xl font-bold text-on-primary">
          <span className="max-h-full truncate [writing-mode:vertical-rl] rotate-180 group-data-[level=far]/map:hidden">{name}</span>
        </span>
      ) : (
        <span style={{ height: crateTitle }} className="flex items-center px-3 text-sm font-semibold text-text-muted group-data-[level=far]/map:hidden">
          <span className="truncate">{name}</span>
        </span>
      )}
    </div>
  )
})

const BayView = memo(function BayView({ data: { bay } }: NodeProps<BayNode>) {
  const { name } = bay.shelf.item
  return (
    <div title={name} className={`size-full rounded-xl bg-background ring-1 ring-border ring-inset ${bay.shelf.status === 'forgotten' ? 'opacity-50' : ''}`}>
      <span style={{ height: bayTitle }} className="flex items-center justify-center overflow-hidden px-1.5 text-center leading-none font-semibold group-data-[level=far]/map:hidden group-data-[level=middle]/map:text-lg group-data-[level=near]/map:text-sm">
        <span className="line-clamp-2 break-words">{name}</span>
      </span>
    </div>
  )
})

/** The lid of a jar, seen from above. */
const LidView = memo(function LidView({ data: { name, colour, faded } }: NodeProps<LidNode>) {
  return (
    <div title={name} className={`flex size-full flex-col items-center ${faded ? 'opacity-50' : ''}`}>
      <svg width="56" height="56" viewBox="0 0 56 56" aria-hidden="true" className="shrink-0">
        <circle cx="28" cy="30" r="25" fill="var(--color-shadow)" opacity="0.2" />
        <circle cx="28" cy="27" r="24" fill={colour} stroke="var(--color-primary)" strokeWidth="4" />
        <circle cx="28" cy="27" r="16" fill="none" stroke="var(--color-surface)" strokeWidth="2" opacity="0.6" />
        <circle cx="28" cy="27" r="6" fill="var(--color-primary)" />
      </svg>
      <span className="line-clamp-2 w-full px-0.5 text-center text-xs leading-tight break-words group-data-[level=far]/map:hidden group-data-[level=middle]/map:hidden">{name}</span>
    </div>
  )
})

const nodeTypes = { block: BlockView, bay: BayView, lid: LidView }

const placed = ({ x, y, width, height }: Rect) => ({ transform: `translate(${x}px, ${y}px)`, width, height })

/** The names of the aisles and crates, over what they hold: readable from afar. */
function FarNames({ plan, dragged }: { plan: Plan; dragged: string | undefined }) {
  return plan.blocks.filter((b) => b.id !== dragged).map((b) => (
    <div key={b.id} style={{ ...placed(b), zIndex: 2000 }} className="pointer-events-none absolute hidden items-center justify-center p-1 group-data-[level=far]/map:flex">
      <span className={`line-clamp-3 max-w-full rounded-xl bg-surface/90 px-2 text-center leading-tight font-bold break-words hyphens-auto ${b.kind === 'aisle' ? 'text-[length:var(--far)] text-primary' : 'text-[length:min(var(--far),2.1rem)] text-text-muted'}`}>
        {department(b.kind === 'aisle' ? b.aisle.name : b.department)}
      </span>
    </div>
  ))
}

function Drawing({ plan, version, movable, selected, look, onSelect, onDrop }: StoreMapProps) {
  const flow = useReactFlow<MapNode>()
  const level = useViewportStore((s) => levelOf(s.transform[2]))
  // Names seen from afar keep their size on screen, by steps: not a drawing per turn of the wheel.
  const farSize = useViewportStore((s) => Math.min(Math.round(14 / Math.max(s.transform[2], 0.05) / 8) * 8, 96))
  const drawn = useMemo(() => nodesOf(plan), [plan])
  const [nodes, setNodes, onNodesChange] = useNodesState(drawn)
  const [aim, setAim] = useState<{ piece: Piece; target: Target | undefined } | null>(null)

  useEffect(() => setNodes(drawn), [drawn, version, setNodes])
  useEffect(() => {
    if (look === 0) return
    const rect = selected && rectOf(plan, selected)
    if (!rect) {
      void flow.fitBounds(wholeOf(plan), { padding: 0 })
      return
    }
    // Close enough to read the products, whatever the size of the piece.
    void flow.setCenter(rect.x + rect.width / 2, rect.y + rect.height / 2, { zoom: selected.kind === 'aisle' || selected.kind === 'crate' ? 0.7 : 1 })
    // Only when asked: a refresh or a tap must not move the map.
  }, [look])

  const aimed = (event: MouseEvent | TouchEvent, id: string) => {
    const point = 'changedTouches' in event ? event.changedTouches[0] : event
    const piece = pieceOf(id)
    return { piece, target: point && dropAt(plan, piece, flow.screenToFlowPosition({ x: point.clientX, y: point.clientY }, { snapToGrid: false })) }
  }
  const lit = aim?.target && targetRect(plan, aim.target, aim.piece.id)
  const chosen = !aim && selected && rectOf(plan, selected)

  return (
    <div data-level={level} style={{ '--far': `${farSize}px` } as CSSProperties} className="group/map relative size-full">
      <ReactFlow
        nodes={nodes} onNodesChange={onNodesChange} nodeTypes={nodeTypes}
        nodesDraggable={movable} nodesConnectable={false} nodesFocusable={false} elementsSelectable={false}
        // The panel does it all with the keyboard: hundreds of stops would not help.
        disableKeyboardA11y deleteKeyCode={null} selectionKeyCode={null} multiSelectionKeyCode={null}
        onInit={() => void flow.fitBounds(wholeOf(plan), { padding: 0 })} minZoom={0.05} maxZoom={2} zoomOnDoubleClick={false} nodeDragThreshold={4}
        onlyRenderVisibleElements
        onNodeClick={(_, node) => onSelect(pieceOf(node.id))} onPaneClick={() => onSelect(null)}
        onNodeDragStart={(_, node) => {
          onSelect(pieceOf(node.id))
          // Above everything while it moves, with what it holds.
          setNodes((now) => now.map((n) => (n.id === node.id ? { ...n, zIndex: 1000 } : n)))
        }}
        onNodeDrag={(event, node) => {
          const next = aimed(event, node.id)
          setAim((now) => (now && JSON.stringify(now) === JSON.stringify(next) ? now : next))
        }}
        onNodeDragStop={(event, node) => {
          setAim(null)
          const { piece, target } = aimed(event, node.id)
          if (target) onDrop(piece, target)
          else setNodes(drawn)
        }}
      >
        <ViewportPortal>
          <div style={{ ...placed({ x: plan.floor.x - 40, y: plan.floor.y - 40, width: plan.floor.width + 80, height: plan.floor.height + 80 }), zIndex: -1 }} className="floor pointer-events-none absolute rounded-3xl ring-1 ring-border" />
          <MapTitle at={plan.floor}>{t.plan.shop}</MapTitle>
          <MapTitle at={plan.reserve}>{t.plan.reserve}</MapTitle>
          <FarNames plan={plan} dragged={aim?.piece.id} />
          {chosen && <div style={{ ...placed(chosen), zIndex: 2001 }} className="pointer-events-none absolute rounded-2xl outline-4 outline-offset-2 outline-text" />}
          {lit && <div style={{ ...placed(lit), zIndex: 999 }} className="pointer-events-none absolute rounded-2xl bg-highlight/40 outline-6 outline-highlight" />}
        </ViewportPortal>
      </ReactFlow>
      {aim && (
        <p role="status" className="pointer-events-none absolute inset-x-0 top-3 z-10 mx-auto w-fit max-w-[90%] rounded-full bg-text px-5 py-2 text-center font-semibold text-background">
          {aim.target ? t.plan.would(plan, aim.piece, aim.target) : t.plan.wouldNothing}
        </p>
      )}
    </div>
  )
}

function MapTitle({ at, children }: { at: Rect; children: string }) {
  return <p style={{ transform: `translate(${at.x}px, ${at.y - 130}px)` }} className="pointer-events-none absolute text-6xl font-bold whitespace-nowrap text-text-muted/70">{children}</p>
}

export default function StoreMap(props: StoreMapProps) {
  return <ReactFlowProvider><Drawing {...props} /></ReactFlowProvider>
}
