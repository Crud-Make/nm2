import { cn } from "cn";

// O símbolo NM redesenhado no grid isométrico de 30° (Thiago, 17/12/2026): barras com a mesma largura visual,
// vãos iguais e simetria de giro de 180° em torno do centro (108; 97,34). Versão "Sobre Royal": símbolo branco
// numa placa Royal Deep Blue, nome em Plus Jakarta Sans.
const TRACADO =
  "M152 0 L216 36.95 L216 158.95 L206 164.72 L172 145.09 L172 185.09 L162 190.87 L76 141.22 L76 118.12 " +
  "L152 162 L152 134.29 L20 58.08 L20 150.08 L44 163.93 L44 86.93 L64 98.48 L64 194.67 L0 157.72 L0 35.72 " +
  "L10 29.95 L44 49.58 L44 9.58 L54 3.81 L140 53.46 L140 76.55 L64 32.67 L64 60.39 L196 136.6 L196 44.6 " +
  "L172 30.74 L172 107.74 L152 96.19 Z";

const LARGURA = 216;
const ALTURA = 194.67;
const PLACA = 32;
const SIMBOLO = 18;

export function SimboloNm({ tamanho = SIMBOLO, cor = "#fff" }: { tamanho?: number; cor?: string }) {
  return (
    <svg
      width={Math.round((tamanho * LARGURA) / ALTURA)}
      height={tamanho}
      viewBox={`0 0 ${LARGURA} ${ALTURA}`}
      aria-hidden
    >
      <path d={TRACADO} fill={cor} />
    </svg>
  );
}

// placa quadrada com o símbolo no centro óptico; o nome tem a mesma altura da placa, alinhado ao meio
export function MarcaDoMenu({ recolhido }: { recolhido: boolean }) {
  return (
    <span className="inline-flex items-center gap-2.5">
      <span
        className="grid shrink-0 place-items-center rounded-lg bg-[#001b7f] ring-1 ring-white/10"
        style={{ width: PLACA, height: PLACA }}
      >
        <SimboloNm />
      </span>
      <span
        role="img"
        aria-label="NM ONE"
        className={cn("leading-none whitespace-nowrap text-white", recolhido && "md:sr-only")}
        style={{
          fontFamily: "'Plus Jakarta Sans', sans-serif",
          fontSize: 18,
          letterSpacing: "0.04em",
        }}
      >
        <span style={{ fontWeight: 800 }}>NM</span>
        <span style={{ fontWeight: 500, color: "#9dd5fa" }}> ONE</span>
      </span>
    </span>
  );
}
