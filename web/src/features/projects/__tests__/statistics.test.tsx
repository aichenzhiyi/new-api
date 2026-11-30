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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import { ProjectStatistics } from '../components/project-statistics'

const totals = {
  token_used: 300,
  prompt_tokens: 100,
  completion_tokens: 200,
  cache_read_tokens: 25,
  cache_creation_tokens: 10,
  count: 2,
  breakdown_known_count: 2,
}
const result = {
  items: [
    {
      ...totals,
      project_id: 7,
      project_code: 'VGS',
      project_name: 'Video',
      department_id: 1,
      supplier_account_id: 1,
      model_name: 'qwen',
    },
  ],
  total: 1,
  summary: totals,
  pending_events: 3,
  collection_enabled: true,
  aggregation_enabled: true,
}
const clients: QueryClient[] = []

function renderStatistics(projectId?: number) {
  useAuthStore.getState().auth.setUser({ id: 10, username: 'manager', role: 1 })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  clients.push(client)
  return render(
    <QueryClientProvider client={client}>
      <ProjectStatistics projectId={projectId} />
    </QueryClientProvider>
  )
}

afterEach(() => {
  clients.splice(0).forEach((client) => client.clear())
  useAuthStore.getState().auth.reset()
})

it('shows project totals without adding cache subsets and uses aligned time boundaries', async () => {
  const get = vi
    .spyOn(api, 'get')
    .mockResolvedValue({ data: { success: true, data: result } })
  renderStatistics()
  const row = await screen.findByRole('row', { name: /VGS（Video）/ })
  expect(within(row).getByText('300')).toBeVisible()
  expect(within(row).getByText('25')).toBeVisible()
  expect(within(row).getByText('10')).toBeVisible()
  expect(screen.getByText('Pending aggregation records')).toBeVisible()
  const params = get.mock.calls[0][1]?.params as {
    start_timestamp: number
    end_timestamp: number
  }
  expect(params.end_timestamp - params.start_timestamp).toBe(86400)
  expect(params.start_timestamp % 3600).toBe(0)
  expect(params.end_timestamp % 3600).toBe(0)
})

it('changing grouping and model filters keeps project-scoped requests', async () => {
  const get = vi
    .spyOn(api, 'get')
    .mockResolvedValue({ data: { success: true, data: result } })
  renderStatistics(7)
  const user = userEvent.setup()
  await screen.findByRole('row', { name: /qwen/ })
  await user.selectOptions(screen.getByLabelText('Group by'), 'supplier')
  await user.selectOptions(screen.getByLabelText('Time range'), '168')
  await user.type(screen.getByLabelText('Model'), 'qwen')
  await user.click(screen.getByRole('button', { name: 'Search' }))
  await waitFor(() =>
    expect(get).toHaveBeenLastCalledWith(
      '/api/projects/7/usage',
      expect.objectContaining({
        params: expect.objectContaining({
          group_by: 'supplier',
          model_name: 'qwen',
          p: 1,
        }),
      })
    )
  )
  const params = get.mock.calls.at(-1)?.[1]?.params as {
    start_timestamp: number
    end_timestamp: number
  }
  expect(params.end_timestamp - params.start_timestamp).toBe(168 * 3600)
})

it('failed requests expose retry and disabled collection does not appear complete', async () => {
  vi.spyOn(api, 'get')
    .mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValueOnce({
      data: {
        success: true,
        data: {
          ...result,
          collection_enabled: false,
          summary: { ...totals, breakdown_known_count: 0 },
        },
      },
    })
  renderStatistics()
  const user = userEvent.setup()
  await user.click(await screen.findByRole('button', { name: 'Retry' }))
  expect(
    await screen.findByText(
      'Usage collection or aggregation is disabled. These totals may be incomplete.'
    )
  ).toBeVisible()
  expect(
    screen.getByText(
      'Some records have no input/output breakdown. Total tokens remain available.'
    )
  ).toBeVisible()
})
