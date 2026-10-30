import { useId } from "react";
import { cn } from "cn";

const TRACADO =
  "M153 0 L216 36 L216 155 L205 161.25 L171.5 142 L171.5 180.5 L161 186.5 " +
  "L76 137.5 L76 117.5 L151 160.5 L151 130.5 L20 55.5 L20 146 L44.5 160 " +
  "L44.5 84.5 L63 95 L63 191 L0 155 L0 36 L11 29.75 L44.5 49 L44.5 10.5 " +
  "L55 4.5 L140 53.5 L140 73.5 L65 30.5 L65 60.5 L196 135.5 L196 45 " +
  "L171.5 31 L171.5 106.5 L153 96 Z";

const ALTURA = 191;
const LARGURA = 216;
const FOLGA = 55 / ALTURA;
const CORPO = 0.6358;

function Simbolo({ tamanho }: { tamanho: number }) {
  const id = useId().replaceAll(":", "");
  return (
    <svg
      width={Math.round((tamanho * LARGURA) / ALTURA)}
      height={tamanho}
      viewBox={`0 0 ${LARGURA} ${ALTURA}`}
      aria-hidden
    >
      <defs>
        <linearGradient id={`${id}-fita`} x1="0" y1="0.18" x2="1" y2="0.82">
          <stop offset="0%" stopColor="#4C8BFF" />
          <stop offset="48%" stopColor="#2864FF" />
          <stop offset="100%" stopColor="#7654F6" />
        </linearGradient>
      </defs>
      <path d={TRACADO} fill={`url(#${id}-fita)`} />
    </svg>
  );
}

// símbolo em 26px; no NM ONE o recolhido sobe para 28, e a coluna estreita já esconde o nome
export function MarcaDoMenu({ recolhido }: { recolhido: boolean }) {
  const tamanho = 26;
  return (
    <span className="inline-flex items-center" style={{ gap: tamanho * FOLGA }}>
      <Simbolo tamanho={tamanho} />
      <span
        className={cn("leading-none font-medium whitespace-nowrap", recolhido && "md:sr-only")}
        style={{ fontSize: tamanho * CORPO, letterSpacing: "0.04em", wordSpacing: "0.02em" }}
      >
        NM ONE
      </span>
    </span>
  );
}
