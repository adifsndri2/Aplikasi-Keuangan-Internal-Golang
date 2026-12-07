const TONE = {
    Valid: 'ok',
    Paid : 'ok',
    Aktif : 'ok',
    Warning : 'warn',
    'Not Paid' : 'warn',
    Error: 'bad',
    Nonaktif : 'bad',
}

export default function Badge({ text }) {
    const t = text || '-'
    return <span className={`badge ${TONE[t] || 'neutral'}`}> {t} </span>
} 