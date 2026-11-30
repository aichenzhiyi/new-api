/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { api } from '@/lib/api'
import { requireServerSuccess } from '@/lib/server-error-message'

import type { CreditPoolValues } from './lib/forms'
import type { CreditPool, CreditPoolOptions, CreditPoolRevision } from './types'

interface Response<T> {
  success: boolean
  message?: string
  data: T
}
export const creditPoolsQueryKey = ['credit-pools'] as const

export async function getCreditPools(
  includeArchived = false
): Promise<CreditPool[]> {
  const response = await api.get<Response<CreditPool[]>>(
    '/api/enterprise/pools',
    { params: { include_archived: includeArchived ? '1' : '0' } }
  )
  return requireServerSuccess(response.data).data
}
export async function getCreditPoolOptions(): Promise<CreditPoolOptions> {
  const response = await api.get<Response<CreditPoolOptions>>(
    '/api/enterprise/pools/options'
  )
  return requireServerSuccess(response.data).data
}
export async function saveCreditPool(
  id: number | undefined,
  values: CreditPoolValues
): Promise<void> {
  const response = id
    ? await api.put<Response<null>>(`/api/enterprise/pools/${id}`, values)
    : await api.post<Response<null>>('/api/enterprise/pools', values)
  requireServerSuccess(response.data)
}
export async function archiveCreditPool(
  id: number,
  reason: string
): Promise<void> {
  const response = await api.post<Response<null>>(
    `/api/enterprise/pools/${id}/archive`,
    { reason }
  )
  requireServerSuccess(response.data)
}
export async function getCreditPoolHistory(
  id: number,
  page: number
): Promise<{ items: CreditPoolRevision[]; total: number }> {
  const response = await api.get<
    Response<{ items: CreditPoolRevision[]; total: number }>
  >(`/api/enterprise/pools/${id}/history`, {
    params: { p: page, page_size: 10 },
  })
  return requireServerSuccess(response.data).data
}
