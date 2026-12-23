import { useMutation, useQuery } from '@tanstack/react-query'
import { AnimatePresence, motion, useMotionValue, useTransform, type PanInfo } from 'motion/react'
import { useState } from 'react'
import { api, type Shelf } from '../api/client'
import { t } from '../i18n'
import { Jar } from '../ui/Jar'
import { BackLink, Button, ButtonLink, Failure, Loading, Problem, Screen } from '../ui/kit'

export function Review() {
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  if (pantry.isPending) return <Loading />
  if (pantry.isError) return <Screen><Failure retry={() => void pantry.refetch()} /></Screen>
  return <Deck initial={pantry.data.filter((s) => s.review)} />
}

type Answer = 'take' | 'keep'

/** The cards are fixed when the review starts: each answer changes the pantry behind. */
function Deck({ initial }: { initial: Shelf[] }) {
  const [cards] = useState(initial)
  const [index, setIndex] = useState(0)
  const [taken, setTaken] = useState(0)
  const [left, setLeft] = useState<Answer>('take')
  const answer = useMutation({
    mutationFn: ({ card, how }: { card: Shelf; how: Answer }) =>
      how === 'take' ? api.add(card.item.id) : api.signal(card.item.id, 'still_have'),
    // The card only leaves once the answer is saved.
    onSuccess: (_, { how }) => {
      setTaken((n) => n + (how === 'take' ? 1 : 0))
      setIndex((i) => i + 1)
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
          <p className="text-lg text-slate">{cards.length === 0 ? t.review.nothing : t.review.added(taken)}</p>
        </div>
        <ButtonLink to="/liste">{t.review.seeList}</ButtonLink>
      </Screen>
    )
  }
  return (
    <Screen>
      <BackLink to="/" />
      <div className="flex items-baseline justify-between gap-4">
        <h2>{t.review.title}</h2>
        <span className="text-slate tabular-nums">{t.review.progress(index + 1, cards.length)}</span>
      </div>
      <div className="relative flex flex-1 items-center justify-center py-2">
        <AnimatePresence mode="wait" custom={left} initial={false}>
          <Card key={card.item.id} card={card} reply={reply} />
        </AnimatePresence>
      </div>
      <Problem show={answer.isError} />
      <div className="grid grid-cols-2 gap-3">
        <Button tone="plain" onClick={() => reply('keep')}>{t.review.keep}</Button>
        <Button onClick={() => reply('take')}>{t.review.take}</Button>
      </div>
    </Screen>
  )
}

const threshold = 110

function Card({ card, reply }: { card: Shelf; reply: (how: Answer) => void }) {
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
      className="flex w-full cursor-grab touch-pan-y flex-col items-center gap-5 rounded-[2rem] bg-porcelain px-6 py-9 text-center ring-3 ring-cobalt select-none ring-inset active:cursor-grabbing"
    >
      <Jar shelf={card} size={124} />
      <h1 className="text-4xl">{card.item.name}</h1>
      <p className="text-lg text-slate">{reason(card)}</p>
    </motion.article>
  )
}

function reason(s: Shelf): string {
  const last = s.lastPurchase ? ` ${t.review.last(s.lastPurchase)}` : ''
  if (s.item.kind === 'always') return t.review.always + last
  if (s.unitDays > 0) return t.review.rhythm(s.unitDays) + last
  return t.review.ranOut + last
}
