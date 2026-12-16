import type { Ref } from "react";

type Humor = "conectando" | "ouvindo" | "falando" | "erro";

// tudo lê --abre (0 a 1), que conversa-por-voz grava no bocaRef a cada quadro: sem re-render do React
const CSS = `
.cl-c{transform-origin:center;transform-box:fill-box}
.cl-respira{animation:cl-respira 3.2s ease-in-out infinite}
.cl-gira{animation:cl-gira 1.4s linear infinite}
.cl-gira-lento{animation:cl-gira 14s linear infinite}
.cl-brilho{opacity:calc(.08 + var(--abre,0) * .5);transform:scale(calc(.9 + var(--abre,0) * .2))}
.cl-barra{transform:scaleY(calc(.25 + var(--abre,0) * var(--k,1)))}
.cl-boca{transform:scaleY(calc(.12 + var(--abre,0) * .88))}
@keyframes cl-respira{0%,100%{transform:scale(1);opacity:.5}50%{transform:scale(1.04);opacity:.9}}
@keyframes cl-gira{to{transform:rotate(360deg)}}
@media (prefers-reduced-motion:reduce){.cl-respira,.cl-gira,.cl-gira-lento{animation:none}.cl-brilho,.cl-barra,.cl-boca{transform:none}}
`;

// 48 barras em volta do logo; cada uma com um peso fixo para a onda não ficar uniforme
const BARRAS = Array.from({ length: 48 }, (_, i) => ({ a: i * 7.5, k: 0.5 + 0.5 * Math.abs(Math.sin(i * 1.7)) }));

// logo oficial do Caco (public/caco.webp, 480x158); a boca fica no tronco do mandacaru do "A"
export function MandacaruFalante({ humor, bocaRef }: { humor: Humor; bocaRef: Ref<SVGGElement> }) {
  const falando = humor === "falando";
  return (
    <svg viewBox="0 0 200 200" className="size-48 text-primary" aria-hidden="true">
      <style>{CSS}</style>
      <defs>
        <radialGradient id="cl-halo">
          <stop offset="55%" stopColor="currentColor" stopOpacity=".5" />
          <stop offset="100%" stopColor="currentColor" stopOpacity="0" />
        </radialGradient>
      </defs>
      <g ref={bocaRef}>
        <circle className={`cl-c ${falando ? "cl-brilho" : "opacity-10"}`} cx="100" cy="100" r="98" fill="url(#cl-halo)" />
        {falando &&
          BARRAS.map((b) => (
            <rect
              key={b.a}
              className="cl-c cl-barra"
              style={{ ["--k" as string]: b.k }}
              x="99"
              y="4"
              width="2"
              height="14"
              rx="1"
              fill="currentColor"
              opacity=".7"
              transform={`rotate(${b.a} 100 100)`}
            />
          ))}
        <circle cx="100" cy="100" r="80" fill="none" stroke="currentColor" strokeOpacity=".2" strokeWidth="1" />
        <circle
          className={`cl-c ${humor === "conectando" ? "cl-gira" : humor === "ouvindo" ? "cl-respira" : "cl-gira-lento"}`}
          cx="100"
          cy="100"
          r="86"
          fill="none"
          stroke="currentColor"
          strokeOpacity={humor === "erro" ? ".15" : ".55"}
          strokeWidth="2"
          strokeDasharray="90 45 30 45 120 210"
          strokeLinecap="round"
        />
        <image href="/caco.webp" x="10" y="70.5" width="180" height="59" preserveAspectRatio="xMidYMid meet" />
        <ellipse className="cl-c cl-boca" cx="80.5" cy="101.3" rx="3" ry="3" fill="#3b1d0e" style={{ transform: falando ? undefined : "scaleY(.12)" }} />
      </g>
    </svg>
  );
}
