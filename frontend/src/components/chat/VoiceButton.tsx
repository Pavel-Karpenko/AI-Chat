'use client'

interface Props {
  enabled: boolean
  speaking: boolean
  onToggle: () => void
  onStop: () => void
}

export function VoiceButton({ enabled, speaking, onToggle, onStop }: Props) {
  return (
    <button
      onClick={speaking ? onStop : onToggle}
      title={speaking ? 'Остановить' : enabled ? 'Выключить голос' : 'Включить голос'}
      className={`flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-sm font-medium transition-colors ${
        speaking
          ? 'bg-red-600 hover:bg-red-500 text-white'
          : enabled
          ? 'bg-green-700 hover:bg-green-600 text-white'
          : 'bg-gray-700 hover:bg-gray-600 text-gray-300'
      }`}
    >
      {speaking ? (
        <>
          <span className="w-2 h-2 rounded-full bg-white animate-pulse" />
          Стоп
        </>
      ) : (
        <>
          <span>{enabled ? '🔊' : '🔇'}</span>
          {enabled ? 'Голос вкл' : 'Голос выкл'}
        </>
      )}
    </button>
  )
}
