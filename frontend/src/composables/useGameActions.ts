import { useGameStore } from '../store/game'

type Card = { id: number; suit: string; rank: string }

export function useGameActions() {
  const game = useGameStore()

  function getCardsByIds(ids: number[]): Card[] {
    const hand2D: Card[][] = (game.view?.myHand ?? []) as Card[][]
    const flat = hand2D.flat()
    const map = new Map<number, Card>()
    for (const c of flat) {
      if (c) map.set(c.id, c)
    }
    return ids
      .map((id) => map.get(id))
      .filter((c): c is Card => Boolean(c))
  }

  function isJoker(card: Card): boolean {
    return card.suit === 'SJ' || card.suit === 'BJ' ||
      card.rank === '小王' || card.rank === '大王' ||
      card.suit === '小王' || card.suit === '大王'
  }

  function splitJokers(ids: number[]) {
    const cards = getCardsByIds(ids)
    const jokers: Card[] = []
    const others: Card[] = []
    for (const c of cards) {
      if (isJoker(c)) jokers.push(c)
      else others.push(c)
    }
    return { jokers, others }
  }

  return { getCardsByIds, isJoker, splitJokers }
}
