/** The notes of a version are written in several languages. They are all
 *  shown, whatever language the interface is in: the notes of a release
 *  are part of the record, not of the interface. */

/** NOTE_LANGUAGES are the languages the notes are written in, and the
 *  order they are shown in. Chinese and English for now. */
export const NOTE_LANGUAGES: { key: string; label: string }[] = [
  { key: "zh-CN", label: "中文" },
  { key: "en-US", label: "English" },
];

/** A group of notes in one language. */
export interface NoteGroup {
  key: string;
  label: string;
  notes: string[];
}

/** notesBy gives the notes of a version in every language they are
 *  written in. */
export function notesBy(
  notes: Record<string, string[]> | undefined,
): NoteGroup[] {
  if (!notes) return [];
  const groups: NoteGroup[] = [];
  for (const lang of NOTE_LANGUAGES) {
    const list = notes[lang.key] ?? [];
    if (list.length > 0) groups.push({ key: lang.key, label: lang.label, notes: list });
  }
  // A language that is not one of the usual ones is not left out.
  for (const [key, list] of Object.entries(notes)) {
    if (list.length > 0 && !groups.some((group) => group.key === key)) {
      groups.push({ key, label: key, notes: list });
    }
  }
  return groups;
}
