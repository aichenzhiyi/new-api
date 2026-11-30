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
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Dialog } from '@/components/dialog'
import { MultiSelect } from '@/components/multi-select'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { handleServerError } from '@/lib/handle-server-error'

import { creditPoolsQueryKey, saveCreditPool } from '../api'
import { creditPoolSchema, type CreditPoolValues } from '../lib/forms'
import type { CreditPool, CreditPoolOptions } from '../types'

export function CreditPoolDialog(props: {
  pool?: CreditPool
  options: CreditPoolOptions
  onClose: () => void
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const form = useForm<CreditPoolValues>({
    resolver: zodResolver(creditPoolSchema),
    defaultValues: props.pool
      ? {
          code: props.pool.code,
          name: props.pool.name,
          supplier_account_id: props.pool.supplier_account_id,
          project_id: props.pool.project_id,
          kind: props.pool.kind,
          unit: props.pool.unit,
          resource_ref: props.pool.resource_ref,
          owner: props.pool.owner,
          description: props.pool.description,
          enabled: props.pool.enabled,
          project_ids: props.pool.project_ids,
          model_ids: props.pool.models.map((model) => model.model_id),
          channel_ids: props.pool.channels.map((channel) => channel.channel_id),
          reason: '',
        }
      : {
          code: '',
          name: '',
          supplier_account_id: 0,
          project_id: 0,
          kind: 'cash',
          unit: '',
          resource_ref: '',
          owner: '',
          description: '',
          enabled: true,
          project_ids: [],
          model_ids: [],
          channel_ids: [],
          reason: '',
        },
  })
  const accountId = form.watch('supplier_account_id')
  const projectId = form.watch('project_id')
  const kind = form.watch('kind')
  const mutation = useMutation({
    mutationFn: (values: CreditPoolValues) =>
      saveCreditPool(props.pool?.id, values),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: creditPoolsQueryKey })
      toast.success(t('Saved successfully'))
      props.onClose()
    },
    onError: (error) => handleServerError(error),
  })
  const fields = [
    { name: 'code', label: t('Pool code'), maxLength: 32 },
    { name: 'name', label: t('Pool name'), maxLength: 128 },
    { name: 'owner', label: t('Owner'), maxLength: 64 },
  ] as const
  const selections = [
    {
      name: 'project_ids',
      label: t('Visible projects'),
      visible: projectId === 0,
      options: props.options.projects
        .filter(
          (project) =>
            project.enabled || props.pool?.project_ids.includes(project.id)
        )
        .map((project) => ({
          value: String(project.id),
          label: `${project.code}（${project.name}）`,
        })),
    },
    {
      name: 'model_ids',
      label: t('Linked models'),
      visible: true,
      options: props.options.models.map((model) => ({
        value: String(model.id),
        label: model.model_name,
      })),
    },
    {
      name: 'channel_ids',
      label: t('Linked channels'),
      visible: true,
      options: props.options.channels
        .filter((channel) => channel.supplier_account_id === accountId)
        .map((channel) => ({ value: String(channel.id), label: channel.name })),
    },
  ] as const
  return (
    <Dialog
      open
      title={props.pool ? t('Edit credit pool') : t('Create credit pool')}
      description={t(
        'Pools identify external balances. Balance entry and recharge records are added in a later batch. Pool status does not change gateway routing.'
      )}
      contentClassName='sm:max-w-2xl'
      showCloseButton={!mutation.isPending}
      onOpenChange={(open) => {
        if (!open && !mutation.isPending) props.onClose()
      }}
      footer={
        <>
          <Button
            variant='outline'
            onClick={props.onClose}
            disabled={mutation.isPending}
          >
            {t('Cancel')}
          </Button>
          <Button
            form='credit-pool-form'
            type='submit'
            disabled={mutation.isPending}
          >
            {mutation.isPending ? t('Saving...') : t('Save')}
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form
          id='credit-pool-form'
          onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        >
          <fieldset className='space-y-4' disabled={mutation.isPending}>
            {fields.map((item) => (
              <FormField
                key={item.name}
                control={form.control}
                name={item.name}
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{item.label}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        maxLength={item.maxLength}
                        autoComplete='off'
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            ))}
            <p className='text-muted-foreground text-sm'>
              {t(
                'Account, ownership, kind, unit and resource batch cannot be changed after creation.'
              )}
            </p>
            <FormField
              control={form.control}
              name='supplier_account_id'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Procurement account')}</FormLabel>
                  <FormControl>
                    <NativeSelect
                      {...field}
                      disabled={!!props.pool}
                      onChange={(event) => {
                        const id = Number(event.target.value)
                        field.onChange(id)
                        form.setValue('channel_ids', [])
                        form.setValue(
                          'unit',
                          kind === 'token'
                            ? 'TOKEN'
                            : (props.options.accounts.find(
                                (account) => account.id === id
                              )?.currency ?? '')
                        )
                      }}
                    >
                      <NativeSelectOption value={0}>
                        {t('Please select')}
                      </NativeSelectOption>
                      {props.options.accounts
                        .filter(
                          (account) =>
                            account.enabled || account.id === accountId
                        )
                        .map((account) => (
                          <NativeSelectOption
                            key={account.id}
                            value={account.id}
                          >
                            {account.name} ({account.currency})
                          </NativeSelectOption>
                        ))}
                    </NativeSelect>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='project_id'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Pool ownership')}</FormLabel>
                  <FormControl>
                    <NativeSelect
                      {...field}
                      disabled={!!props.pool}
                      onChange={(event) => {
                        field.onChange(Number(event.target.value))
                        form.setValue('project_ids', [])
                      }}
                    >
                      <NativeSelectOption value={0}>
                        {t('Shared pool')}
                      </NativeSelectOption>
                      {props.options.projects
                        .filter(
                          (project) =>
                            project.enabled || project.id === projectId
                        )
                        .map((project) => (
                          <NativeSelectOption
                            key={project.id}
                            value={project.id}
                          >
                            {project.code}（{project.name}）
                          </NativeSelectOption>
                        ))}
                    </NativeSelect>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='kind'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Pool kind')}</FormLabel>
                  <FormControl>
                    <NativeSelect
                      {...field}
                      disabled={!!props.pool}
                      onChange={(event) => {
                        field.onChange(event.target.value)
                        form.setValue('resource_ref', '')
                        form.setValue(
                          'unit',
                          event.target.value === 'token'
                            ? 'TOKEN'
                            : (props.options.accounts.find(
                                (account) => account.id === accountId
                              )?.currency ?? '')
                        )
                      }}
                    >
                      <NativeSelectOption value='cash'>
                        {t('Cash balance')}
                      </NativeSelectOption>
                      <NativeSelectOption value='gift'>
                        {t('Gift credit')}
                      </NativeSelectOption>
                      <NativeSelectOption value='token'>
                        {t('Token resource package')}
                      </NativeSelectOption>
                    </NativeSelect>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='unit'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Unit')}</FormLabel>
                  <FormControl>
                    <Input {...field} readOnly />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            {kind === 'token' && (
              <FormField
                control={form.control}
                name='resource_ref'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Resource batch reference')}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        maxLength={64}
                        disabled={!!props.pool}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}
            {selections
              .filter((selection) => selection.visible)
              .map((selection) => (
                <FormField
                  key={selection.name}
                  control={form.control}
                  name={selection.name}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{selection.label}</FormLabel>
                      <FormControl>
                        <MultiSelect
                          id={`pool-${selection.name}`}
                          allowCreate={false}
                          disabled={mutation.isPending}
                          options={selection.options}
                          selected={field.value.map(String)}
                          onChange={(values) =>
                            field.onChange(values.map(Number))
                          }
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              ))}
            <FormField
              control={form.control}
              name='description'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Description')}</FormLabel>
                  <FormControl>
                    <Textarea {...field} maxLength={255} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='enabled'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Enabled')}</FormLabel>
                  <FormControl>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                      disabled={mutation.isPending}
                    />
                  </FormControl>
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='reason'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Change reason')}</FormLabel>
                  <FormControl>
                    <Textarea {...field} maxLength={255} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </fieldset>
        </form>
      </Form>
    </Dialog>
  )
}
