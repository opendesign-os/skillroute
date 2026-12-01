export type Tone = 'gray' | 'orange' | 'blue' | 'green' | 'red'

export const tones: Record<Tone, string> = {
  gray: 'bg-[#f2f3f5] text-[#4b5563]',
  orange: 'bg-[#fff1e6] text-[#c2410c]',
  blue: 'bg-[#eaf0ff] text-[#1d4ed8]',
  green: 'bg-[#e8f6ee] text-[#15803d]',
  red: 'bg-[#fdecec] text-[#c81e1e]',
}
