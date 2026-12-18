import type { Channel, ResultType } from './types/api'

export const CHANNELS: readonly Channel[] = ['polling', 'webhook', 'excel']

export const RESULTS: readonly ResultType[] = ['accepted', 'duplicate', 'stale', 'conflict', 'rejected']

export const CDMS_HEALTH_URL = '/health'
export const EMULATOR_HEALTH_URL = '/emulator/health'
