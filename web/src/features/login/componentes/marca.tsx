// Símbolo NM simétrico (grade isométrica de 30°), o mesmo do menu: branco numa placa Royal Deep Blue (PR 669).
const TRACADO =
  "M152 0 L216 36.95 L216 158.95 L206 164.72 L172 145.09 L172 185.09 L162 190.87 L76 141.22 L76 118.12 " +
  "L152 162 L152 134.29 L20 58.08 L20 150.08 L44 163.93 L44 86.93 L64 98.48 L64 194.67 L0 157.72 L0 35.72 " +
  "L10 29.95 L44 49.58 L44 9.58 L54 3.81 L140 53.46 L140 76.55 L64 32.67 L64 60.39 L196 136.6 L196 44.6 " +
  "L172 30.74 L172 107.74 L152 96.19 Z";

const LARGURA = 216;
const ALTURA = 194.67;

export function MarcaNmOne({ tamanho = 64 }: { tamanho?: number }) {
  const simbolo = Math.round(tamanho * 0.5);
  return (
    <span
      role="img"
      aria-label="NM ONE"
      className="inline-flex items-center justify-center rounded-xl bg-[#001b7f] ring-1 ring-white/10"
      style={{ width: tamanho, height: tamanho }}
    >
      <svg
        width={Math.round((simbolo * LARGURA) / ALTURA)}
        height={simbolo}
        viewBox={`0 0 ${LARGURA} ${ALTURA}`}
        aria-hidden="true"
      >
        <path d={TRACADO} fill="#fff" />
      </svg>
    </span>
  );
}
