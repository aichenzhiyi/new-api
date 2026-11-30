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
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import { ArchiveCreditPoolDialog } from '../components/archive-credit-pool-dialog'
import { CreditPoolDialog } from '../components/credit-pool-dialog'
import { CreditPoolHistory } from '../components/credit-pool-history'
import { CreditPools } from '../index'
import type { CreditPool, CreditPoolOptions } from '../types'

const pool: CreditPool = {
  id: 7,
  code: 'PROJECT_A_GIFT',
  name: 'Project gift',
  supplier_account_id: 1,
  account_name: 'Alibaba procurement',
  project_id: 3,
  project_code: 'VGS',
  project_name: 'Video system',
  kind: 'gift',
  unit: 'CNY',
  resource_ref: '',
  owner: 'Buyer',
  description: 'Project resources',
  enabled: true,
  created_time: 1700000000,
  updated_time: 1700000000,
  archived_time: 0,
  project_ids: [],
  projects: [],
  models: [{ model_id: 10, model_name: 'qwen-plus' }],
  channels: [{ channel_id: 20, channel_name: 'Alibaba route' }],
  can_manage: true,
}
const options: CreditPoolOptions = {
  can_create: true,
  accounts: [
    { id: 1, name: 'Alibaba procurement', currency: 'CNY', enabled: true },
  ],
  projects: [{ id: 3, code: 'VGS', name: 'Video system', enabled: true }],
  models: [{ id: 10, model_name: 'qwen-plus' }],
  channels: [{ id: 20, name: 'Alibaba route', supplier_account_id: 1 }],
}
const clients: QueryClient[] = []
function renderFeature(element: React.ReactElement, role = 100) {
  useAuthStore.getState().auth.setUser({ id: 1, username: 'operator', role })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  clients.push(client)
  return render(
    <QueryClientProvider client={client}>{element}</QueryClientProvider>
  )
}
afterEach(() => {
  clients.forEach((client) => client.clear())
  clients.length = 0
  localStorage.clear()
  useAuthStore.getState().auth.reset()
})

describe('credit pool management', () => {
  it('creating a Token package derives its unit and submits the external resource identity', async () => {
    const post = vi
      .spyOn(api, 'post')
      .mockResolvedValue({ data: { success: true } })
    const close = vi.fn()
    renderFeature(<CreditPoolDialog options={options} onClose={close} />)
    const user = userEvent.setup()
    await user.type(screen.getByLabelText('Pool code'), 'QWEN_TOKENS')
    await user.type(screen.getByLabelText('Pool name'), 'Purchased package')
    await user.selectOptions(screen.getByLabelText('Procurement account'), '1')
    expect(screen.getByLabelText('Unit')).toHaveValue('CNY')
    await user.selectOptions(screen.getByLabelText('Pool kind'), 'token')
    expect(screen.getByLabelText('Unit')).toHaveValue('TOKEN')
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(screen.getByLabelText('Resource batch reference')).toHaveAttribute(
      'aria-invalid',
      'true'
    )
    expect(post).not.toHaveBeenCalled()
    await user.type(
      screen.getByLabelText('Resource batch reference'),
      'ORDER_2026'
    )
    await user.type(
      screen.getByLabelText('Change reason'),
      'Register official package'
    )
    await user.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(close).toHaveBeenCalled())
    expect(post).toHaveBeenCalledWith(
      '/api/enterprise/pools',
      expect.objectContaining({
        supplier_account_id: 1,
        project_id: 0,
        project_ids: [],
        kind: 'token',
        unit: 'TOKEN',
        resource_ref: 'ORDER_2026',
        reason: 'Register official package',
      })
    )
  })
  it('editing an exclusive pool keeps its identity disabled and preserves model and channel associations', async () => {
    const put = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const close = vi.fn()
    renderFeature(
      <CreditPoolDialog
        pool={pool}
        options={{ ...options, can_create: false }}
        onClose={close}
      />,
      1
    )
    expect(screen.getByLabelText('Procurement account')).toBeDisabled()
    expect(screen.getByLabelText('Pool ownership')).toBeDisabled()
    expect(screen.getByLabelText('Pool kind')).toBeDisabled()
    expect(screen.queryByLabelText('Visible projects')).not.toBeInTheDocument()
    const user = userEvent.setup()
    await user.clear(screen.getByLabelText('Pool name'))
    await user.type(screen.getByLabelText('Pool name'), 'Updated gift')
    await user.type(screen.getByLabelText('Change reason'), 'Correct title')
    await user.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(close).toHaveBeenCalled())
    expect(put).toHaveBeenCalledWith(
      '/api/enterprise/pools/7',
      expect.objectContaining({
        name: 'Updated gift',
        project_id: 3,
        supplier_account_id: 1,
        kind: 'gift',
        unit: 'CNY',
        model_ids: [10],
        channel_ids: [20],
      })
    )
  })
  it('a failed save retains entered data and allows retry', async () => {
    const put = vi
      .spyOn(api, 'put')
      .mockResolvedValueOnce({
        data: { success: false, message: 'Revision unavailable' },
      })
      .mockResolvedValue({ data: { success: true } })
    const close = vi.fn()
    renderFeature(
      <CreditPoolDialog pool={pool} options={options} onClose={close} />
    )
    const user = userEvent.setup()
    await user.type(screen.getByLabelText('Change reason'), 'Update owner')
    await user.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
    )
    expect(close).not.toHaveBeenCalled()
    expect(screen.getByLabelText('Change reason')).toHaveValue('Update owner')
    await user.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(close).toHaveBeenCalled())
    expect(put).toHaveBeenCalledTimes(2)
  })
  it('project viewers see a shared pool without edit, archive or history actions', async () => {
    vi.spyOn(api, 'get').mockImplementation(async (url) => ({
      data: {
        success: true,
        data:
          url === '/api/enterprise/pools/options'
            ? { ...options, can_create: false }
            : [
                {
                  ...pool,
                  project_id: 0,
                  models: [],
                  channels: [],
                  can_manage: false,
                },
              ],
      },
    }))
    renderFeature(<CreditPools />, 1)
    expect(await screen.findByText('Project gift')).toBeInTheDocument()
    expect(screen.getByText('Shared pool')).toBeInTheDocument()
    expect(screen.getByText('Read only')).toBeInTheDocument()
    for (const name of ['Edit credit pool', 'Create credit pool', 'History']) {
      expect(screen.queryByRole('button', { name })).not.toBeInTheDocument()
    }
  })
  it('loading failure offers retry and an empty successful response shows the empty state', async () => {
    const get = vi
      .spyOn(api, 'get')
      .mockRejectedValueOnce(new Error('Offline'))
      .mockImplementation(async (url) => ({
        data: {
          success: true,
          data: url === '/api/enterprise/pools/options' ? options : [],
        },
      }))
    renderFeature(<CreditPools />)
    const user = userEvent.setup()
    await user.click(await screen.findByRole('button', { name: /retry/i }))
    expect(await screen.findByText('No credit pools')).toBeInTheDocument()
    expect(get).toHaveBeenCalledWith('/api/enterprise/pools', {
      params: { include_archived: '0' },
    })
  })
  it('archiving requires a reason and disables repeated submission while pending', async () => {
    let finish: (value: unknown) => void = () => undefined
    const post = vi.spyOn(api, 'post').mockImplementation(
      () =>
        new Promise((resolve) => {
          finish = resolve
        })
    )
    const close = vi.fn()
    renderFeature(<ArchiveCreditPoolDialog pool={pool} onClose={close} />)
    const user = userEvent.setup()
    const dialog = within(screen.getByRole('alertdialog'))
    expect(dialog.getByRole('button', { name: 'Archive' })).toBeDisabled()
    await user.type(screen.getByLabelText('Change reason'), 'Retire package')
    await user.click(dialog.getByRole('button', { name: 'Archive' }))
    expect(dialog.getByRole('button', { name: 'Archive' })).toBeDisabled()
    expect(screen.getByLabelText('Change reason')).toBeDisabled()
    expect(close).not.toHaveBeenCalled()
    finish({ data: { success: true } })
    await waitFor(() => expect(close).toHaveBeenCalled())
    expect(post).toHaveBeenCalledWith('/api/enterprise/pools/7/archive', {
      reason: 'Retire package',
    })
  })
  it('canceling archive closes the confirmation without a request', async () => {
    const post = vi.spyOn(api, 'post')
    const close = vi.fn()
    renderFeature(<ArchiveCreditPoolDialog pool={pool} onClose={close} />)
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Cancel' }))
    expect(close).toHaveBeenCalled()
    expect(post).not.toHaveBeenCalled()
  })
  it('a failed archive keeps its reason and allows retry without closing', async () => {
    const post = vi
      .spyOn(api, 'post')
      .mockResolvedValueOnce({
        data: { success: false, message: 'Revision unavailable' },
      })
      .mockResolvedValue({ data: { success: true } })
    const close = vi.fn()
    renderFeature(<ArchiveCreditPoolDialog pool={pool} onClose={close} />)
    const user = userEvent.setup()
    await user.type(screen.getByLabelText('Change reason'), 'Retire package')
    await user.click(screen.getByRole('button', { name: 'Archive' }))
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Archive' })).toBeEnabled()
    )
    expect(close).not.toHaveBeenCalled()
    expect(screen.getByLabelText('Change reason')).toHaveValue('Retire package')
    await user.click(screen.getByRole('button', { name: 'Archive' }))
    await waitFor(() => expect(close).toHaveBeenCalled())
    expect(post).toHaveBeenCalledTimes(2)
  })
  it('including archived pools retrieves retained records with history but no edit controls', async () => {
    const get = vi.spyOn(api, 'get').mockImplementation(async (url, config) => {
      if (url === '/api/enterprise/pools/options') {
        return { data: { success: true, data: options } }
      }
      const params = config?.params as { include_archived?: string } | undefined
      const rows =
        params?.include_archived === '1'
          ? [{ ...pool, archived_time: 1700000001, can_manage: false }]
          : []
      return { data: { success: true, data: rows } }
    })
    renderFeature(<CreditPools />)
    await screen.findByText('No credit pools')
    await userEvent
      .setup()
      .click(screen.getByRole('switch', { name: 'Include archived pools' }))
    expect(await screen.findByText('Project gift')).toBeInTheDocument()
    expect(screen.getByText('Archived')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'History' })).toBeEnabled()
    expect(
      screen.queryByRole('button', { name: 'Edit credit pool' })
    ).not.toBeInTheDocument()
    expect(get).toHaveBeenCalledWith('/api/enterprise/pools', {
      params: { include_archived: '1' },
    })
  })
  it('history displays the recorded configuration and disables navigation past the final page', async () => {
    const get = vi.spyOn(api, 'get').mockResolvedValue({
      data: {
        success: true,
        data: {
          total: 1,
          items: [
            {
              id: 1,
              pool_id: 7,
              actor_id: 1,
              effective_at: 1700000000,
              action: 'create',
              reason: 'Original registration',
              configuration: { ...pool, name: 'Original gift' },
            },
          ],
        },
      },
    })
    renderFeature(<CreditPoolHistory pool={pool} onClose={() => undefined} />)
    expect(await screen.findByText(/Original gift/)).toBeInTheDocument()
    expect(screen.getByText(/Original registration/)).toBeInTheDocument()
    expect(screen.getByText(/qwen-plus/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
    expect(get).toHaveBeenCalledWith('/api/enterprise/pools/7/history', {
      params: { p: 1, page_size: 10 },
    })
  })
})
