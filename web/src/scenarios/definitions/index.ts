import type { Scenario } from '../types';
import { auth } from './auth';
import { guards } from './guards';
import { happyPath } from './happyPath';
import { lastUnit } from './lastUnit';
import { orderLifecycle } from './orderLifecycle';
import { bannedSeller, timeoutSeller } from './restriction';

export const scenarios: Scenario[] = [
  auth,
  happyPath,
  guards,
  lastUnit,
  orderLifecycle,
  bannedSeller,
  timeoutSeller,
];
