export const accent = (name: string) => `var(--chart-${([...name].reduce((sum, character) => sum + (character.codePointAt(0) ?? 0), 0) % 6) + 1})`

export const wash = (color: string) => `color-mix(in oklab, ${color} 15%, transparent)`
