import type { Highlighter } from 'shiki'
import MarkdownIt from 'markdown-it'
import front from 'markdown-it-front-matter'
import { parseDocument } from 'yaml'

const languages: Record<string, string> = { md: 'markdown', yaml: 'yaml', yml: 'yaml', py: 'python', sh: 'shellscript', json: 'json', toml: 'toml', js: 'javascript', ts: 'typescript', xml: 'xml', xsd: 'xml', html: 'html', css: 'css', txt: 'text' }
const themes = { light: 'github-light', dark: 'github-dark' }

export const language = (path: string): string | undefined => languages[path.split('.').at(-1)?.toLowerCase() ?? '']

let loading: Promise<Highlighter> | undefined

const highlighter = () =>
  (loading ??= Promise.all([import('shiki'), import('shiki/engine/javascript')]).then(([{ createHighlighter }, { createJavaScriptRegexEngine }]) =>
    createHighlighter({ themes: Object.values(themes), langs: [...new Set(Object.values(languages))].filter((name) => name !== 'text'), engine: createJavaScriptRegexEngine() }),
  ))

const text = (value: unknown): string => (typeof value === 'string' ? value : Array.isArray(value) ? value.map(text).join(', ') : JSON.stringify(value))

function fields(head: string) {
  const document = parseDocument(head)
  const data: unknown = document.errors.length ? undefined : document.toJS()
  return data && typeof data === 'object' && !Array.isArray(data) ? Object.entries(data).map(([key, value]) => ({ key, value: text(value) })) : undefined
}

export async function markup(path: string, source: string) {
  const shiki = await highlighter()
  const code = (value: string, name: string) => shiki.codeToHtml(value, { lang: shiki.getLoadedLanguages().includes(name) ? name : 'text', themes, defaultColor: 'light-dark()' })
  const kind = language(path) ?? 'text'
  if (kind !== 'markdown') return { html: code(source, kind), properties: [] }

  let head = ''
  const md = new MarkdownIt({ linkify: true, highlight: code })
  md.use(front, (value: string) => (head = value))
  const link = md.renderer.rules.link_open ?? ((tokens, index, options, _env, self) => self.renderToken(tokens, index, options))
  md.renderer.rules.link_open = (tokens, index, options, env, self) => {
    const token = tokens[index]!
    const href = String(token.attrGet('href') ?? '')
    if (/^[a-z][a-z\d+.-]*:/i.test(href)) {
      token.attrSet('target', '_blank')
      token.attrSet('rel', 'noopener noreferrer nofollow')
    }
    else {
      token.attrSet('href', '#')
      if (!href.startsWith('#')) token.attrSet('data-path', decodeURIComponent(new URL(href, `file:///${path}`).pathname.slice(1)))
    }
    return link(tokens, index, options, env, self)
  }
  md.renderer.rules.image = (tokens, index) => `<span class="text-muted-foreground">[${md.utils.escapeHtml(tokens[index]!.content)}]</span>`

  const body = md.render(source)
  const properties = head ? fields(head) : []
  return properties ? { html: body, properties } : { html: code(head, 'yaml') + body, properties: [] }
}
