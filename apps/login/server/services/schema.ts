import { standard } from '../repositories'
import { configure } from './auth'

export const auth = configure(standard)
