import { useMutation, useQuery } from '@tanstack/react-query'
import { AnimatePresence, motion, useMotionValue, useTransform, type PanInfo } from 'motion/react'
import { useState } from 'react'
import { api, type PantryShelf, type Shelf } from '../api/client'
import { t } from '../i18n'
import { Jar } from '../ui/Jar'
import { Levelled } from '../ui/Level'
import { BackLink, Button, ButtonLink, Failure, Loading, Problem, Screen } from '../ui/kit'
import { ProductChoice } from '../ui/ProductChoice'
import { productToOrder, saveAnswer, type Answer } from './products'

export function Review() {
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  if (pantry.isPending) return <Loading />
  if (pantry.isError) return <Screen><Failure retry={() => void pantry.refetch()} /></Screen>
  return <Deck initial={pantry.data.filter((s) => s.review)} />
}

/** The cards are fixed when the review starts: each answer changes the pantry behind. */
function Deck({ initial }: { initial: PantryShelf[] }) {
  const [cards] = useState(initial)
  const [index, setIndex] = useState(0)
  const [taken, setTaken] = useState(0)
  const [left, setLeft] = useState<Answer>('take')
  const [chosen, setChosen] = useState('')
  const answer = useMutation({
    mutationFn: ({ card, how }: { card: PantryShelf; how: Answer }) => saveAnswer(card, how, chosen),
    // The card only leaves once the answer is saved.
    onSuccess: (_, { how }) => {
      setTaken((n) => n + (how === 'take' ? 1 : 0))
      setIndex((i) => i + 1)
      setChosen('')
    },
  })
  const card = cards[index]
  const reply = (how: Answer) => {
    if (!card || answer.isPending) return
    setLeft(how)
    answer.mutate({ card, how })
  }

  if (!card) {
    return (
      <Screen>
        <BackLink to="/" />
        <div role="status" className="flex flex-col gap-3">
          <h1>{t.review.done}</h1>
          <p className="text-lg text-text-muted">{cards.length === 0 ? t.review.nothing : t.review.added(taken)}</p>
        </div>
        <ButtonLink to="/liste">{t.review.seeList}</ButtonLink>
      </Screen>
    )
  }
  const toOrder = productToOrder(card.products, '', chosen)
  return (
    <Screen>
      <BackLink to="/" />
      <div className="flex items-baseline justify-between gap-4">
        <h2>{t.review.title}</h2>
        <span className="text-text-muted tabular-nums">{t.review.progress(index + 1, cards.length)}</span>
      </div>
      <div className="relative flex flex-1 items-center justify-center py-2">
        <AnimatePresence mode="wait" custom={left} initial={false}>
          <Card key={card.item.id} card={card} compact={toOrder !== undefined} reply={reply} />
        </AnimatePresence>
      </div>
      {/* Outside the card: scrolling or choosing must not swipe it. */}
      {toOrder && (
        <ProductChoice
          key={card.item.id} name="order" products={card.products} chosen={toOrder} choose={setChosen}
          disabled={answer.isPending} listClass="-mx-1 max-h-[30dvh] overflow-y-auto p-1"
        >
          <legend className="mb-1 text-lg font-semibold"><Levelled level="product">{t.item.toOrder}</Levelled></legend>
        </ProductChoice>
      )}
      <div className="sticky bottom-0 z-10 -mx-5 flex flex-col gap-2 bg-background px-5 pt-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))]">
        <Problem show={answer.isError} />
        <div className="grid grid-cols-2 gap-3">
          <Button tone="plain" onClick={() => reply('keep')}>{t.review.keep}</Button>
          <Button onClick={() => reply('take')}>{t.review.take}</Button>
        </div>
      </div>
    </Screen>
  )
}

const threshold = 110

/** Compact, it leaves room for the choice of a product on a small phone. */
function Card({ card, compact, reply }: { card: Shelf; compact: boolean; reply: (how: Answer) => void }) {
  const x = useMotionValue(0)
  const rotate = useTransform(x, [-200, 200], [-7, 7])
  const onDragEnd = (_: unknown, info: PanInfo) => {
    if (info.offset.x > threshold) reply('take')
    if (info.offset.x < -threshold) reply('keep')
  }
  return (
    <motion.article
      drag="x"
      dragSnapToOrigin
      dragElastic={0.6}
      onDragEnd={onDragEnd}
      style={{ x, rotate }}
      variants={{
        exit: (how: Answer) => ({ x: how === 'take' ? 360 : -360, opacity: 0, transition: { duration: 0.18 } }),
      }}
      initial={{ opacity: 0, scale: 0.96 }}
      animate={{ opacity: 1, scale: 1, transition: { duration: 0.16 } }}
      exit="exit"
      className={`flex w-full cursor-grab touch-pan-y items-center gap-5 rounded-card bg-surface px-6 ring-1 ring-border select-none ring-inset shadow-card active:cursor-grabbing ${compact ? 'py-5' : 'flex-col py-9 text-center'}`}
    >
      <Jar shelf={card} size={compact ? 64 : 124} />
      <div className={`flex min-w-0 flex-col ${compact ? 'flex-1 gap-1' : 'gap-5'}`}>
        <h1 className={`break-words ${compact ? '' : 'text-4xl'}`}>{card.item.name}</h1>
        <p className={`text-text-muted ${compact ? '' : 'text-lg'}`}>{reason(card)}</p>
      </div>
    </motion.article>
  )
}

function reason(s: Shelf): string {
  const last = s.lastPurchase ? ` ${t.review.last(s.lastPurchase)}` : ''
  if (s.item.kind === 'always') return t.review.always + last
  if (s.unitDays > 0) return t.review.rhythm(s.unitDays) + last
  return t.review.ranOut + last
}
