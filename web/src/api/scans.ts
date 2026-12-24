import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef } from 'react'
import { api } from './client'

/** Every second while a collection runs, never otherwise. */
export const refreshWhile = (running: boolean) => (running ? 1000 : false)

export const useScans = () =>
  useQuery({
    queryKey: ['scans'],
    queryFn: api.scans,
    refetchInterval: (q) => refreshWhile(q.state.data?.some((s) => s.status === 'running') ?? false),
  })

/** Refreshes every screen when a collection ends, whatever the screen shown meanwhile. */
export function useRefreshAfterScans() {
  const client = useQueryClient()
  const latest = useScans().data?.[0]
  const ended = latest && latest.status !== 'running' ? latest.id : ''
  const known = useRef<string>(undefined)
  const loaded = latest !== undefined
  useEffect(() => {
    if (!loaded) return
    if (known.current !== undefined && ended && ended !== known.current) void client.invalidateQueries()
    if (known.current === undefined || ended) known.current = ended
  }, [client, ended, loaded])
}
