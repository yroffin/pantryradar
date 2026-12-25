import { ReactFlow, ReactFlowProvider, useNodesState, useReactFlow, useViewportStore, ViewportPortal, type Node, type NodeProps } from '@xyflow/react'
import '@xyflow/react/dist/base.css'
import { memo, useEffect, useMemo, useState, type CSSProperties, type ReactNode } from 'react'
import { department, t } from '../i18n'
import { dropAt, familyRow, familySize, farDrop, freeColumn, inner, packRow, nameSize, rectOf, targetRect, tile, title, wholeOf, type Bay, type Block, type Piece, type Plan, type Rect, type Target } from '../screens/plan'
import type { Coming } from '../screens/stocking'
import { colourOf } from './Jar'
import { Levelled } from './Level'
import { Pack } from './Pack'

// The only module that knows React Flow (ADR 0021). What a drop means is decided in plan.ts.

/** In a proposal: what comes in, and what does not change. */
type Mark = 'new' | 'same' | undefined
type BlockNode = Node<{ block: Block; mark: Mark }, 'block'>
type BayNode = Node<{ bay: Bay; mark: Mark }, 'bay'>
type LidNode = Node<{ name: string; colour: string; faded: boolean }, 'lid'>
type MapNode = BlockNode | BayNode | LidNode

export interface StoreMapProps {
  plan: Plan
  /** A proposal is shown: what comes in stands out. */
  coming?: Coming | undefined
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

function nodesOf(plan: Plan, coming?: Coming): MapNode[] {
  return plan.blocks.flatMap((block): MapNode[] => {
    const id = nodeId({ kind: block.kind, id: block.id })
    const { x, y, width, height } = block
    const mark: Mark = !coming ? undefined : coming.created.has(block.id) ? 'new' : coming.receiving.has(block.id) ? undefined : 'same'
    return [
      { id, type: 'block', position: { x, y }, width, height, data: { block, mark } },
      ...block.bays.flatMap((bay): MapNode[] => {
        const bayId = nodeId({ kind: 'family', id: bay.shelf.item.id })
        const { name } = bay.shelf.item
        const same = coming !== undefined && !coming.families.has(bay.shelf.item.id)
        return [
          { id: bayId, type: 'bay', parentId: id, position: { x: bay.x, y: bay.y }, width: bay.width, height: bay.height, data: { bay, mark: !coming ? undefined : same ? 'same' : 'new' } },
          ...bay.lids.map((lid): LidNode => ({
            id: nodeId({ kind: 'product', id: lid.product.id }), type: 'lid', parentId: bayId, position: { x: lid.x, y: lid.y }, ...tile, style: { pointerEvents: 'none' },
            data: { name: lid.product.name, colour: colourOf(name) ?? '', faded: same || bay.shelf.status === 'forgotten' },
          })),
        ]
      }),
    ]
  })
}

/** From afar, only the aisles have a name; then the families, then the products. */
const levelOf = (zoom: number) => (zoom < 0.5 ? 'far' : zoom < 0.85 ? 'middle' : 'near')

/** The size of all that is under the names of the aisles: families, products, counts. Larger when less close, to be read. */
const small = { far: 15, middle: 15, near: 12 }

const BlockView = memo(function BlockView({ data: { block, mark } }: NodeProps<BlockNode>) {
  const aisle = block.kind === 'aisle'
  const name = department(aisle ? block.aisle.name : block.department)
  const width = block.width - 2 * inner
  // An aisle has its icon. A crate is not one yet.
  const icon = aisle ? 2.5 : 0
  const sizes = {
    '--near': `${nameSize(name, aisle ? width - 110 : width, title - 10, 22, icon)}px`,
    '--wide': `${nameSize(name, width, title + farDrop - 12, 72, icon)}px`,
    '--title': `${title + farDrop - 4}px`,
    height: title,
  } as CSSProperties
  return (
    <div title={name} className={`relative size-full rounded-2xl bg-surface ${mark === 'new' ? 'outline-3 outline-dashed outline-primary group-data-[level=far]/map:outline-8' : 'ring-2 ring-border group-data-[level=far]/map:ring-5'} ${mark === 'same' ? 'opacity-50' : ''} ${aisle ? 'shadow-card' : ''}`}>
      {aisle && <span className="absolute top-4 left-0 h-7 w-1.5 rounded-r-full bg-primary group-data-[level=far]/map:hidden" />}
      <div style={sizes} className="flex items-center gap-3 px-3.5 group-data-[level=far]/map:h-(--title)! group-data-[level=far]/map:justify-center group-data-[level=far]/map:text-center">
        <span className={`min-w-0 text-[length:var(--near)] leading-[1.1] font-bold group-data-[level=far]/map:text-[length:min(var(--far),var(--wide))] ${aisle ? '' : 'text-text-muted'}`}>
          {aisle ? <Levelled level="aisle" size="1em" unsaid className="text-left">{name}</Levelled> : name}
        </span>
        {aisle && <span className="ml-auto shrink-0 text-(length:--small) text-text-muted group-data-[level=far]/map:hidden">{mark === 'new' && `${t.stock.fresh}, `}{t.plan.count(block.bays.length)}</span>}
      </div>
      {block.boards.map((y) => (
        <span key={y} style={{ top: y, left: inner, right: inner }} className={`absolute h-1 translate-y-(--drop) rounded-full ${aisle ? 'bg-primary/50' : 'bg-border'}`} />
      ))}
    </div>
  )
})

const BayView = memo(function BayView({ data: { bay, mark } }: NodeProps<BayNode>) {
  const { name } = bay.shelf.item
  const sizes = { '--fit': `${familySize(name, bay.width - 8, small.middle)}px` } as CSSProperties
  // On each of its shelves, when it has several.
  const rows = [...new Set([0, ...bay.lids.map((lid) => lid.y)])]
  return (
    <div title={name} style={sizes} className={`size-full rounded-xl hover:bg-muted/50 [.dragging>&]:bg-muted ${mark === 'same' || bay.shelf.status === 'forgotten' ? 'opacity-50' : ''}`}>
      {/* From afar, it goes down with the products, clear of the name of the aisle. */}
      <span className={`absolute inset-x-0 top-(--drop) bottom-0 rounded-xl border-2 border-dashed ${mark === 'new' ? 'border-primary' : 'border-text-muted/50'} group-data-[level=far]/map:border-4`} />
      {rows.map((y) => (
        <span key={y} style={{ top: y + packRow + 4, '--row': `${familyRow}px` } as CSSProperties} className="absolute inset-x-0 flex h-(--row) items-center justify-center px-1 text-center text-[length:min(var(--small),var(--fit))] leading-none font-semibold group-data-[level=far]/map:hidden group-data-[level=middle]/map:h-14 group-data-[level=middle]/map:leading-tight group-data-[level=near]/map:leading-none">
          <Levelled level="family" size="1em" unsaid textClass="line-clamp-2">{name}</Levelled>
        </span>
      ))}
    </div>
  )
})

/** Between the product and its name, the name of the family is the one to touch. */
const LidView = memo(function LidView({ data: { name, colour, faded } }: NodeProps<LidNode>) {
  return (
    <div title={name} className={`relative size-full ${faded ? 'opacity-50' : ''}`}>
      <span style={{ height: packRow }} className="pointer-events-auto flex translate-y-(--drop) items-end justify-center">
        <Pack colour={colour} size={56} />
      </span>
      <span style={{ top: packRow + familyRow + 4 }} className="pointer-events-auto absolute inset-x-0 line-clamp-2 px-0.5 text-center text-(length:--small) leading-tight break-words text-text-muted group-data-[level=far]/map:hidden group-data-[level=middle]/map:hidden">{name}</span>
    </div>
  )
})

const nodeTypes = { block: BlockView, bay: BayView, lid: LidView }

const placed = ({ x, y, width, height }: Rect) => ({ transform: `translate(${x}px, ${y}px)`, width, height })
const around = ({ x, y, width, height }: Rect, by: number): Rect => ({ x: x - by, y: y - by, width: width + 2 * by, height: height + 2 * by })

function Drawing({ plan, coming, version, movable, selected, look, onSelect, onDrop }: StoreMapProps) {
  const flow = useReactFlow<MapNode>()
  const level = useViewportStore((s) => levelOf(s.transform[2]))
  // Names seen from afar keep their size on screen, by steps: not a drawing per turn of the wheel.
  const farSize = useViewportStore((s) => Math.min(Math.round(14 / Math.max(s.transform[2], 0.05) / 4) * 4, 96))
  const drawn = useMemo(() => nodesOf(plan, coming), [plan, coming])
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
  const waiting = plan.blocks.reduce((n, b) => n + (b.kind === 'crate' ? b.bays.length : 0), 0)
  const chosen = !aim && selected && rectOf(plan, selected)

  return (
    <div data-level={level} style={{ '--far': `${farSize}px`, '--small': `${small[level]}px`, '--drop': level === 'far' ? `${farDrop}px` : '0px' } as CSSProperties} className="group/map relative size-full">
      <ReactFlow
        nodes={nodes} onNodesChange={onNodesChange} nodeTypes={nodeTypes}
        nodesDraggable={movable} nodesConnectable={false} nodesFocusable={false} elementsSelectable={false}
        // The panel does it all with the keyboard: hundreds of stops would not help.
        disableKeyboardA11y deleteKeyCode={null} selectionKeyCode={null} multiSelectionKeyCode={null}
        onInit={() => void flow.fitBounds(wholeOf(plan), { padding: 0 })} minZoom={0.02} maxZoom={2} zoomOnDoubleClick={false} nodeDragThreshold={4}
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
          <div style={{ ...placed(around(plan.floor, 40)), zIndex: -1 }} className="floor pointer-events-none absolute rounded-3xl ring-2 ring-border group-data-[level=far]/map:ring-5" />
          {movable && <div style={{ ...placed(freeColumn(plan)), zIndex: -1 }} className="pointer-events-none absolute flex items-center justify-center rounded-2xl text-(length:--far) text-text-muted/70 outline-3 outline-border outline-dashed group-data-[level=far]/map:outline-6">{t.plan.free}</div>}
          <MapTitle at={plan.floor}>{t.plan.shop}</MapTitle>
          {waiting > 0 && (
            <>
              <div style={{ ...placed(around(plan.reserve, 40)), zIndex: -1 }} className="pointer-events-none absolute rounded-3xl outline-3 outline-border outline-dashed group-data-[level=far]/map:outline-6" />
              <MapTitle at={plan.reserve}>{t.plan.reserve}<span className="ml-[0.75em] text-(length:--far) font-normal">{t.plan.toPlace(waiting)}</span></MapTitle>
            </>
          )}
          {chosen && <div style={{ ...placed(chosen), zIndex: 2001 }} className="pointer-events-none absolute rounded-2xl outline-4 outline-offset-2 outline-text" />}
          {lit && <div style={{ ...placed(lit), zIndex: 999 }} className="pointer-events-none absolute rounded-2xl bg-highlight/40 outline-6 outline-highlight" />}
        </ViewportPortal>
      </ReactFlow>
      {aim && (
        <p role="status" className="pointer-events-none absolute inset-x-0 top-3 z-10 mx-auto w-fit max-w-[90%] rounded-full bg-text px-5 py-2 text-center text-sm font-semibold text-background">
          {aim.target ? t.plan.would(plan, aim.piece, aim.target) : t.plan.wouldNothing}
        </p>
      )}
    </div>
  )
}

/** As large on screen at every distance, above the ground it names. */
function MapTitle({ at, children }: { at: Rect; children: ReactNode }) {
  return <p style={{ transform: `translate(${at.x}px, ${at.y - 52}px) translateY(-100%)` }} className="pointer-events-none absolute text-[length:calc(var(--far)*1.3)] leading-none font-bold whitespace-nowrap text-text-muted/70">{children}</p>
}

export default function StoreMap(props: StoreMapProps) {
  return <ReactFlowProvider><Drawing {...props} /></ReactFlowProvider>
}
