import { useEffect, useRef, type Ref } from "react";

type Humor = "conectando" | "ouvindo" | "falando" | "erro";

// tudo lê --abre (0 a 1), que conversa-por-voz grava no bocaRef a cada quadro: sem re-render do React
const CSS = `
.cl-c{transform-origin:center;transform-box:fill-box}
.cl-respira{animation:cl-respira 3.2s ease-in-out infinite}
.cl-gira{animation:cl-gira 1.4s linear infinite}
.cl-gira-lento{animation:cl-gira 14s linear infinite}
.cl-brilho{opacity:calc(.08 + var(--abre,0) * .5);transform:scale(calc(.9 + var(--abre,0) * .2))}
.cl-barra{transform:scaleY(calc(.25 + var(--abre,0) * var(--k,1)))}
.cl-boca{transform:scaleY(calc(.15 + var(--abre,0) * 1.1))}
.cl-olho{transition:transform .08s}
.cl-pisca .cl-olho{transform:scaleY(.1)}
.cl-espia{animation:cl-espia 4s ease-in-out infinite}
@keyframes cl-espia{0%,30%,100%{transform:translateX(0)}40%,55%{transform:translateX(-3px)}65%,80%{transform:translateX(3px)}}
@keyframes cl-respira{0%,100%{transform:scale(1);opacity:.5}50%{transform:scale(1.04);opacity:.9}}
@keyframes cl-gira{to{transform:rotate(360deg)}}
@media (prefers-reduced-motion:reduce){.cl-respira,.cl-gira,.cl-gira-lento{animation:none}.cl-espia{animation:none}.cl-brilho,.cl-barra,.cl-boca{transform:none}}
`;

// 48 barras em volta do logo; cada uma com um peso fixo para a onda não ficar uniforme
const BARRAS = Array.from({ length: 48 }, (_, i) => ({
  a: i * 7.5,
  k: 0.5 + 0.5 * Math.abs(Math.sin(i * 1.7)),
}));

// logo oficial do Caco (public/caco.webp, 480x158); olhos acima do logo, boca abaixo da palavra CACO
export function MandacaruFalante({ humor, bocaRef }: { humor: Humor; bocaRef: Ref<SVGGElement> }) {
  const falando = humor === "falando";
  const rosto = useRef<SVGGElement>(null);
  // pisca a cada 3 a 5 s, em intervalo aleatório
  useEffect(() => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    let t: number;
    const agenda = () => {
      t = window.setTimeout(
        () => {
          rosto.current?.classList.add("cl-pisca");
          t = window.setTimeout(() => {
            rosto.current?.classList.remove("cl-pisca");
            agenda();
          }, 140);
        },
        3000 + Math.random() * 2000,
      );
    };
    agenda();
    return () => clearTimeout(t);
  }, []);
  return (
    <svg viewBox="0 0 200 200" className="size-48 text-primary" aria-hidden="true">
      <style>{CSS}</style>
      <defs>
        <radialGradient id="cl-halo">
          <stop offset="55%" stopColor="currentColor" stopOpacity=".5" />
          <stop offset="100%" stopColor="currentColor" stopOpacity="0" />
        </radialGradient>
        <filter id="cl-luz" x="-50%" y="-50%" width="200%" height="200%">
          <feGaussianBlur stdDeviation="1.5" result="b" />
          <feMerge>
            <feMergeNode in="b" />
            <feMergeNode in="SourceGraphic" />
          </feMerge>
        </filter>
      </defs>
      <g ref={bocaRef}>
        <circle
          className={`cl-c ${falando ? "cl-brilho" : "opacity-10"}`}
          cx="100"
          cy="100"
          r="98"
          fill="url(#cl-halo)"
        />
        {falando &&
          BARRAS.map((b) => (
            <g key={b.a} transform={`rotate(${b.a} 100 100)`}>
              <rect
                className="cl-c cl-barra"
                style={{ ["--k" as string]: b.k }}
                x="98.5"
                y="2"
                width="3"
                height="14"
                rx="1"
                fill="currentColor"
                filter="url(#cl-luz)"
              />
            </g>
          ))}
        <circle
          cx="100"
          cy="100"
          r="76"
          fill="none"
          stroke="currentColor"
          strokeOpacity=".45"
          strokeWidth="2"
        />
        <circle
          className={`cl-c ${humor === "conectando" ? "cl-gira" : humor === "ouvindo" ? "cl-respira" : "cl-gira-lento"}`}
          cx="100"
          cy="100"
          r="83"
          fill="none"
          stroke="currentColor"
          strokeOpacity={humor === "erro" ? ".25" : "1"}
          strokeWidth="4"
          filter="url(#cl-luz)"
          strokeDasharray="90 45 30 45 120 210"
          strokeLinecap="round"
        />
        {/* disco branco: o webp tem fundo branco, então o fundo vira um selo redondo */}
        <circle cx="100" cy="100" r="70" fill="#fff" stroke="currentColor" strokeOpacity=".3" />
        <image
          href="/caco.webp"
          x="35"
          y="83"
          width="130"
          height="42.8"
          preserveAspectRatio="xMidYMid meet"
        />
        <g ref={rosto} className={humor === "ouvindo" ? "cl-c cl-espia" : undefined}>
          {falando ? (
            <g fill="none" stroke="#1e2a6e" strokeWidth="5" strokeLinecap="round">
              <path d="M74 66 q11 -15 22 0" />
              <path d="M104 66 q11 -15 22 0" />
            </g>
          ) : (
            <g>
              {[85, 115].map((x) => (
                <g key={x} className="cl-c cl-olho">
                  <ellipse cx={x} cy="62" rx="9" ry="12" fill="#1e2a6e" />
                  <circle cx={x + 3} cy="57" r="3.2" fill="#fff" />
                  <circle cx={x - 3} cy="67" r="1.4" fill="#fff" opacity=".7" />
                </g>
              ))}
            </g>
          )}
        </g>
        <ellipse
          className="cl-c cl-boca"
          cx="100"
          cy="136"
          rx="9"
          ry="6"
          fill="#b3263a"
          stroke="#1e2a6e"
          strokeWidth="1.5"
          style={{ transform: falando ? undefined : "scaleY(.2)" }}
        />
      </g>
    </svg>
  );
}
