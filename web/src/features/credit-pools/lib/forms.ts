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
import { z } from 'zod'

export const creditPoolSchema = z
  .object({
    code: z
      .string()
      .trim()
      .regex(/^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$/, 'Invalid parameters'),
    name: z.string().trim().min(1, 'Required').max(128),
    supplier_account_id: z.number().int().positive('Required'),
    project_id: z.number().int().nonnegative(),
    kind: z.enum(['cash', 'gift', 'token']),
    unit: z.string().min(1, 'Required').max(8),
    resource_ref: z.string().trim().max(64),
    owner: z.string().trim().max(64),
    description: z.string().trim().max(255),
    enabled: z.boolean(),
    project_ids: z.array(z.number().int().positive()).max(1000),
    model_ids: z.array(z.number().int().positive()).max(1000),
    channel_ids: z.array(z.number().int().positive()).max(1000),
    reason: z.string().trim().min(1, 'Required').max(255),
  })
  .superRefine((values, ctx) => {
    if (values.kind === 'token' && !values.resource_ref) {
      ctx.addIssue({
        code: 'custom',
        path: ['resource_ref'],
        message: 'Required',
      })
    }
    if (values.channel_ids.length > 0 && values.model_ids.length === 0) {
      ctx.addIssue({
        code: 'custom',
        path: ['model_ids'],
        message: 'Select pool models before linking channels',
      })
    }
  })
export type CreditPoolValues = z.infer<typeof creditPoolSchema>
