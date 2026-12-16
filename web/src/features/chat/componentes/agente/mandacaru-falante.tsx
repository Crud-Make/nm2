import type { Ref } from "react";

type Humor = "conectando" | "ouvindo" | "falando" | "erro";

// keyframes locais; prefers-reduced-motion desliga tudo
const CSS = `
.cl-logo{transform-origin:center;transform-box:fill-box}
.cl-respira{animation:cl-respira 3.2s ease-in-out infinite}
.cl-fala{transform:scale(calc(1 + var(--abre,0) * .06));transition:transform 80ms linear}
.cl-anel{opacity:calc(.15 + var(--abre,0) * .6);transition:opacity 80ms linear}
.cl-gira{animation:cl-gira 1.4s linear infinite;transform-origin:center;transform-box:fill-box}
@keyframes cl-respira{0%,100%{transform:scale(1)}50%{transform:scale(1.03)}}
@keyframes cl-gira{to{transform:rotate(360deg)}}
@media (prefers-reduced-motion:reduce){.cl-respira,.cl-gira{animation:none}.cl-fala{transform:none;transition:none}.cl-anel{transition:none}}
`;

// logo oficial do Caco (public/caco.webp); bocaRef recebe --abre (0 a 1) com o volume da fala
export function MandacaruFalante({ humor, bocaRef }: { humor: Humor; bocaRef: Ref<SVGGElement> }) {
  const falando = humor === "falando";
  return (
    <svg viewBox="0 0 200 200" className="size-48 text-primary" aria-hidden="true">
      <style>{CSS}</style>
      <g ref={bocaRef}>
        {falando && <circle className="cl-anel" cx="100" cy="100" r="96" fill="none" stroke="currentColor" strokeWidth="3" />}
        {humor === "conectando" && (
          <circle className="cl-gira" cx="100" cy="100" r="96" fill="none" stroke="currentColor" strokeOpacity=".35" strokeWidth="3" strokeDasharray="120 484" strokeLinecap="round" />
        )}
        <g className={`cl-logo ${humor === "ouvindo" ? "cl-respira" : falando ? "cl-fala" : ""}`}>
          <image href="/caco.webp" x="24" y="24" width="152" height="152" preserveAspectRatio="xMidYMid meet" />
        </g>
      </g>
    </svg>
  );
}
