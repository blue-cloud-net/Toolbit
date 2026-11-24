import { describe, expect, it } from 'vitest';

import { repairNoteKey } from '@/tools/certificates/repairNote';

describe('repairNoteKey', () => {
  it('把已知结论码映射成短键', () => {
    expect(repairNoteKey('reached_root')).toBe('reachedRoot');
    expect(repairNoteKey('already_complete')).toBe('alreadyComplete');
    expect(repairNoteKey('missing_intermediate')).toBe('missingIntermediate');
  });

  it('未知码回落到 unknown', () => {
    expect(repairNoteKey('something_else')).toBe('unknown');
    expect(repairNoteKey('')).toBe('unknown');
  });
});
