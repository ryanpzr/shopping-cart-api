import type { Scenario } from '../types';
import { auth } from './auth';
import { guards } from './guards';
import { happyPath } from './happyPath';

export const scenarios: Scenario[] = [auth, happyPath, guards];
