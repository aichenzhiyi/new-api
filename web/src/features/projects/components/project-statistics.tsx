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
import type {
  ColumnDef,
  ColumnFiltersState,
  PaginationState,
} from '@tanstack/react-table'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTablePage, useDataTable } from '@/components/data-table'
import { ErrorState } from '@/components/error-state'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { toIntlLocale } from '@/i18n/languages'
import { api } from '@/lib/api'
import { formatNumber, formatTimestampToDate } from '@/lib/format'
import { requireServerSuccess } from '@/lib/server-error-message'
import { useAuthStore } from '@/stores/auth-store'

interface UsageTotals {
  token_used: number
  prompt_tokens: number
  completion_tokens: number
  cache_read_tokens: number
  cache_creation_tokens: number
  count: number
  breakdown_known_count: number
}
interface UsageRow extends UsageTotals {
  project_id: number
  project_code: string
  project_name: string
  department_id: number
  department_code: string
  department_name: string
  supplier_account_id: number
  supplier_account_name: string
  model_name: string
  created_at: number
}
interface UsageResult {
  items: UsageRow[]
  total: number
  summary: UsageTotals
  pending_events: number
  collection_enabled: boolean
  aggregation_enabled: boolean
}
const emptyRows: UsageRow[] = []

export function ProjectStatistics(props: { projectId?: number }) {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const actorId = useAuthStore((state) => state.auth.user?.id)
  const [hours, setHours] = useState(24)
  const [groupBy, setGroupBy] = useState(props.projectId ? 'model' : 'project')
  const [model, setModel] = useState('')
  const [modelFilter, setModelFilter] = useState('')
  const [end, setEnd] = useState(
    () => (Math.floor(Date.now() / 3600000) + 1) * 3600
  )
  const [pagination, setPagination] = useState<PaginationState>({
    pageIndex: 0,
    pageSize: 10,
  })
  const [columnFilters, setColumnFilters] = useState<ColumnFiltersState>([])
  const start = end - hours * 3600
  const query = useQuery({
    queryKey: [
      'project-statistics',
      actorId,
      props.projectId,
      start,
      end,
      groupBy,
      modelFilter,
      pagination,
    ],
    queryFn: async () => {
      const response = await api.get<{
        success: boolean
        message?: string
        data: UsageResult
      }>(
        props.projectId
          ? `/api/projects/${props.projectId}/usage`
          : '/api/projects/usage',
        {
          params: {
            start_timestamp: start,
            end_timestamp: end,
            group_by: groupBy,
            model_name: modelFilter,
            p: pagination.pageIndex + 1,
            page_size: pagination.pageSize,
          },
        }
      )
      return requireServerSuccess(response.data).data
    },
  })
  const columns = useMemo<ColumnDef<UsageRow>[]>(
    () => [
      {
        id: 'dimension',
        header: t('Group by'),
        accessorFn: (row) => {
          if (groupBy === 'project') {
            return row.project_id
              ? `${row.project_code}（${row.project_name}）`
              : t('Unassigned (personal or legacy)')
          }
          if (groupBy === 'department') {
            return row.department_id
              ? `${row.department_code}（${row.department_name}）`
              : t('Unknown')
          }
          if (groupBy === 'supplier') {
            return (
              row.supplier_account_name || t('Unassigned procurement account')
            )
          }
          if (groupBy === 'hour') return formatTimestampToDate(row.created_at)
          return row.model_name
        },
        meta: { mobileTitle: true },
      },
      ...(
        [
          ['token_used', 'Total Tokens'],
          ['prompt_tokens', 'Input Tokens'],
          ['completion_tokens', 'Output Tokens'],
          ['cache_read_tokens', 'Cache Read Tokens'],
          ['cache_creation_tokens', 'Cache Creation Tokens'],
          ['count', 'Consumption records'],
        ] as const
      ).map(([key, label]) => ({
        accessorKey: key,
        header: t(label),
        cell: ({ row }: { row: { original: UsageRow } }) =>
          formatNumber(row.original[key], locale),
      })),
    ],
    [groupBy, locale, t]
  )
  const { table } = useDataTable({
    data: query.data?.items ?? emptyRows,
    columns,
    pagination,
    onPaginationChange: setPagination,
    manualPagination: true,
    totalCount: query.data?.total ?? 0,
    columnFilters,
    onColumnFiltersChange: setColumnFilters,
  })
  return (
    <div className='flex h-full min-h-0 flex-col gap-3'>
      <div className='flex flex-wrap items-end gap-3'>
        <div className='space-y-1'>
          <Label htmlFor='usage-period'>{t('Time range')}</Label>
          <NativeSelect
            id='usage-period'
            value={hours}
            onChange={(event) => {
              setHours(Number(event.target.value))
              setPagination({ ...pagination, pageIndex: 0 })
            }}
          >
            <NativeSelectOption value={24}>
              {t('Last 24 hours')}
            </NativeSelectOption>
            <NativeSelectOption value={168}>
              {t('Last 7 days')}
            </NativeSelectOption>
            <NativeSelectOption value={720}>
              {t('Last 30 days')}
            </NativeSelectOption>
          </NativeSelect>
        </div>
        <div className='space-y-1'>
          <Label htmlFor='usage-group'>{t('Group by')}</Label>
          <NativeSelect
            id='usage-group'
            value={groupBy}
            onChange={(event) => {
              setGroupBy(event.target.value)
              setPagination({ ...pagination, pageIndex: 0 })
            }}
          >
            <NativeSelectOption value='project'>
              {t('Credential project')}
            </NativeSelectOption>
            <NativeSelectOption value='department'>
              {t('Cost-bearing department')}
            </NativeSelectOption>
            <NativeSelectOption value='supplier'>
              {t('Procurement account name')}
            </NativeSelectOption>
            <NativeSelectOption value='model'>{t('Model')}</NativeSelectOption>
            <NativeSelectOption value='hour'>{t('Hour')}</NativeSelectOption>
          </NativeSelect>
        </div>
        <form
          className='flex items-end gap-2'
          onSubmit={(event) => {
            event.preventDefault()
            setModelFilter(model.trim())
            setPagination({ ...pagination, pageIndex: 0 })
          }}
        >
          <div className='space-y-1'>
            <Label htmlFor='usage-model'>{t('Model')}</Label>
            <Input
              id='usage-model'
              value={model}
              onChange={(event) => setModel(event.target.value)}
            />
          </div>
          <Button type='submit' variant='outline'>
            {t('Search')}
          </Button>
        </form>
        <Button
          variant='outline'
          onClick={() => {
            setEnd((Math.floor(Date.now() / 3600000) + 1) * 3600)
            void query.refetch()
          }}
        >
          {t('Refresh')}
        </Button>
      </div>
      <p className='text-muted-foreground text-xs'>
        {formatTimestampToDate(start)} — {formatTimestampToDate(end)} ·{' '}
        {t('Hourly buckets; the end time is excluded.')}
      </p>
      {query.data && (
        <>
          <dl className='grid grid-cols-2 gap-3 rounded-lg border p-3 sm:grid-cols-4'>
            <div>
              <dt>{t('Total Tokens')}</dt>
              <dd className='text-xl font-semibold'>
                {formatNumber(query.data.summary.token_used, locale)}
              </dd>
            </div>
            <div>
              <dt>{t('Input Tokens')}</dt>
              <dd>{formatNumber(query.data.summary.prompt_tokens, locale)}</dd>
            </div>
            <div>
              <dt>{t('Output Tokens')}</dt>
              <dd>
                {formatNumber(query.data.summary.completion_tokens, locale)}
              </dd>
            </div>
            <div>
              <dt>{t('Pending aggregation records')}</dt>
              <dd>{formatNumber(query.data.pending_events, locale)}</dd>
            </div>
          </dl>
          {(!query.data.collection_enabled ||
            !query.data.aggregation_enabled) && (
            <p role='status'>
              {t(
                'Usage collection or aggregation is disabled. These totals may be incomplete.'
              )}
            </p>
          )}
          {query.data.summary.breakdown_known_count <
            query.data.summary.count && (
            <p role='status'>
              {t(
                'Some records have no input/output breakdown. Total tokens remain available.'
              )}
            </p>
          )}
        </>
      )}
      <p className='text-muted-foreground text-xs'>
        {t(
          'Cache tokens are shown separately and are not added to total tokens. Consumption records are not unique requests.'
        )}
      </p>
      {query.isError ? (
        <ErrorState onRetry={() => void query.refetch()} />
      ) : (
        <DataTablePage
          table={table}
          columns={columns}
          isLoading={query.isPending}
          isFetching={query.isFetching}
          emptyTitle={t('No project usage records')}
          skeletonKeyPrefix='project-statistics'
        />
      )}
    </div>
  )
}
