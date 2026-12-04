const TOOL_RULES: Array<{ pattern: RegExp; letter: string; color: string }> = [
  { pattern: /chatgpt|openai/i, letter: 'G', color: '#10a37f' },
  { pattern: /claude|anthropic/i, letter: 'C', color: '#d97757' },
  { pattern: /github|copilot/i, letter: 'G', color: '#24292f' },
  { pattern: /cursor/i, letter: 'C', color: '#1a1a1a' },
  { pattern: /figma/i, letter: 'F', color: '#f24e1e' },
  { pattern: /gemini|google/i, letter: 'G', color: '#4285f4' },
]

export default function ToolBadge({ tool, size = 'md' }: { tool: string; size?: 'sm' | 'md' | 'lg' }) {
  const match = TOOL_RULES.find((rule) => rule.pattern.test(tool || ''))
  const letter = match?.letter || (tool || 'A').trim().slice(0, 1).toUpperCase()
  return (
    <span className={`tool-badge ${size === 'md' ? '' : size}`} style={{ background: match?.color || '#6b7a90' }}>
      {letter}
    </span>
  )
}
