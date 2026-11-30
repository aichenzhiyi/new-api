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
import { useQuery } from '@tanstack/react-query'
import type { ColumnDef, ColumnFiltersState } from '@tanstack/react-table'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  DataTablePage,
  StaticRowActions,
  TruncatedCell,
  useDataTable,
} from '@/components/data-table'
import { ErrorState } from '@/components/error-state'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { formatTimestampToDate } from '@/lib/format'
import { useAuthStore } from '@/stores/auth-store'

import {
  creditPoolsQueryKey,
  getCreditPoolOptions,
  getCreditPools,
} from './api'
import { ArchiveCreditPoolDialog } from './components/archive-credit-pool-dialog'
import { CreditPoolDialog } from './components/credit-pool-dialog'
import { CreditPoolHistory } from './components/credit-pool-history'
import type { CreditPool } from './types'

const emptyPools: CreditPool[] = []

export function CreditPools() {
  const { t } = useTranslation()
  const userId = useAuthStore((state) => state.auth.user?.id)
  const [includeArchived, setIncludeArchived] = useState(false)
  const pools = useQuery({
    queryKey: [...creditPoolsQueryKey, userId, 'list', includeArchived],
    queryFn: () => getCreditPools(includeArchived),
  })
  const options = useQuery({
    queryKey: [...creditPoolsQueryKey, userId, 'options'],
    queryFn: getCreditPoolOptions,
  })
  const [editor, setEditor] = useState<CreditPool | 'new' | null>(null)
  const [archiving, setArchiving] = useState<CreditPool | null>(null)
  const [history, setHistory] = useState<CreditPool | null>(null)
  const [columnFilters, setColumnFilters] = useState<ColumnFiltersState>([])
  const columns = useMemo<ColumnDef<CreditPool>[]>(
    () => [
      {
        accessorKey: 'code',
        header: t('Pool code'),
        meta: { mobileTitle: true },
      },
      {
        accessorKey: 'name',
        header: t('Pool name'),
        cell: ({ row }) => <TruncatedCell>{row.original.name}</TruncatedCell>,
      },
      { accessorKey: 'account_name', header: t('Procurement account') },
      {
        id: 'ownership',
        header: t('Pool ownership'),
        accessorFn: (pool) =>
          pool.project_id === 0
            ? t('Shared pool')
            : `${pool.project_code}（${pool.project_name}）`,
      },
      {
        accessorKey: 'kind',
        header: t('Pool kind'),
        cell: ({ row }) => {
          if (row.original.kind === 'cash') return t('Cash balance')
          if (row.original.kind === 'gift') return t('Gift credit')
          return t('Token resource package')
        },
      },
      { accessorKey: 'unit', header: t('Unit') },
      { accessorKey: 'resource_ref', header: t('Resource batch reference') },
      { accessorKey: 'owner', header: t('Owner') },
      {
        id: 'models',
        header: t('Linked models'),
        accessorFn: (pool) =>
          pool.models.map((model) => model.model_name).join(', ') || '—',
      },
      {
        id: 'channels',
        header: t('Linked channels'),
        accessorFn: (pool) =>
          pool.channels.map((channel) => channel.channel_name).join(', ') ||
          '—',
      },
      {
        id: 'state',
        header: t('Status'),
        accessorFn: (pool) => {
          if (pool.archived_time > 0) return t('Archived')
          return pool.enabled ? t('Enabled') : t('Disabled')
        },
      },
      {
        accessorKey: 'updated_time',
        header: t('Updated At'),
        cell: ({ row }) => formatTimestampToDate(row.original.updated_time),
      },
      {
        id: 'actions',
        header: t('Actions'),
        cell: ({ row }) => (
          <div className='flex items-center justify-end gap-1'>
            {(options.data?.can_create || row.original.project_id > 0) && (
              <Button
                variant='ghost'
                size='sm'
                onClick={() => setHistory(row.original)}
              >
                {t('History')}
              </Button>
            )}
            {row.original.can_manage && row.original.archived_time === 0 && (
              <StaticRowActions
                editLabel={t('Edit credit pool')}
                deleteLabel={t('Archive credit pool')}
                menuLabel={t('Actions')}
                editDisabled={!options.data}
                onEdit={() => setEditor(row.original)}
                onDelete={() => setArchiving(row.original)}
              />
            )}
            {!row.original.can_manage && row.original.archived_time === 0 && (
              <span className='text-muted-foreground text-xs'>
                {t('Read only')}
              </span>
            )}
          </div>
        ),
      },
    ],
    [options.data, t]
  )
  const { table } = useDataTable({
    data: pools.data ?? emptyPools,
    columns,
    getRowId: (row) => String(row.id),
    columnFilters,
    onColumnFiltersChange: setColumnFilters,
  })
  if (pools.isError || options.isError) {
    return (
      <ErrorState
        onRetry={() => {
          void pools.refetch()
          void options.refetch()
        }}
      />
    )
  }
  return (
    <div className='flex h-full min-h-0 flex-col gap-4'>
      <p className='text-muted-foreground text-sm'>
        {t(
          'Pools identify external balances. Balance entry and recharge records are added in a later batch. Pool status does not change gateway routing.'
        )}
      </p>
      <p className='text-muted-foreground text-sm'>
        {t(
          'Global administrators create pools and maintain shared pools. Project managers maintain their exclusive pools. Shared project views hide other projects and channel details.'
        )}
      </p>
      <div className='flex flex-wrap items-center justify-between gap-3'>
        <div className='flex items-center gap-2'>
          <Switch
            id='include-archived-pools'
            checked={includeArchived}
            onCheckedChange={setIncludeArchived}
          />
          <Label htmlFor='include-archived-pools'>
            {t('Include archived pools')}
          </Label>
        </div>
        {options.data?.can_create && (
          <Button
            onClick={() => setEditor('new')}
            disabled={options.data.accounts.every(
              (account) => !account.enabled
            )}
          >
            {t('Create credit pool')}
          </Button>
        )}
      </div>
      <DataTablePage
        table={table}
        columns={columns}
        isLoading={pools.isPending || options.isPending}
        isFetching={pools.isFetching || options.isFetching}
        skeletonKeyPrefix='credit-pools'
        toolbarProps={{ searchKey: 'name', searchPlaceholder: t('Search') }}
        emptyTitle={t('No credit pools')}
        emptyDescription={t(
          'Ask a global administrator to register an external balance and assign its projects.'
        )}
      />
      {editor !== null && options.data && (
        <CreditPoolDialog
          pool={editor === 'new' ? undefined : editor}
          options={options.data}
          onClose={() => setEditor(null)}
        />
      )}
      {archiving && (
        <ArchiveCreditPoolDialog
          pool={archiving}
          onClose={() => setArchiving(null)}
        />
      )}
      {history && (
        <CreditPoolHistory pool={history} onClose={() => setHistory(null)} />
      )}
    </div>
  )
}
