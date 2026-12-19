export async function paginate<Key extends string, Cursor extends string | number, Page extends Record<Key, unknown[]> & { next?: Cursor }>(key: Key, load: (after?: Cursor) => Promise<Page>): Promise<Page[Key]> {
  const all: unknown[] = []
  for (let after: Cursor | undefined; ;) {
    const page = await load(after)
    all.push(...page[key])
    if (!page.next) return all as Page[Key]
    after = page.next
  }
}
