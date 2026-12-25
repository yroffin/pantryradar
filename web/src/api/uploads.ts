import { pb } from './client'

export interface Batch {
  /** Never the same twice: the files themselves cannot tell two analyses apart. */
  id: number
  files: File[]
}

let batches = 0
export const newBatch = (files: File[]): Batch => ({ id: ++batches, files })

// The files chosen on a screen for the next one. An address cannot hold them.
let chosen = newBatch([])
export const chosenFiles = () => chosen
export const choose = (files: File[]) => { chosen = newBatch(files) }

pb.authStore.onChange((token) => {
  if (!token) choose([])
})
