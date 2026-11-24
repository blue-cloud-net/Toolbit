/**
 * `cert-chain-repair` 的结论码 → i18n 键。
 *
 * 后端 `note` 是稳定枚举（`reached_root` / `already_complete` / `missing_intermediate`），
 * 前端按码取本地化文案，不直接展示英文原文。
 */

const NOTE_KEYS: Record<string, string> = {
  reached_root: 'reachedRoot',
  already_complete: 'alreadyComplete',
  missing_intermediate: 'missingIntermediate',
};

/** 把结论码映射成词条里的短键；未知码回落到 `unknown`。 */
export function repairNoteKey(note: string): string {
  return NOTE_KEYS[note] ?? 'unknown';
}
