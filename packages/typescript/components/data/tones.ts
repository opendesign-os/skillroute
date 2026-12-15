export const tones = {
  gray: 'bg-tone-gray text-tone-gray-foreground',
  orange: 'bg-tone-orange text-tone-orange-foreground',
  blue: 'bg-tone-blue text-tone-blue-foreground',
  green: 'bg-tone-green text-tone-green-foreground',
  red: 'bg-tone-red text-tone-red-foreground',
}

export type Tone = keyof typeof tones

export const tint = (name: string) => `var(--chart-${([...name].reduce((sum, character) => sum + (character.codePointAt(0) ?? 0), 0) % 5) + 1})`
