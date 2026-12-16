import type { Ref } from "react";

type Humor = "conectando" | "ouvindo" | "falando" | "erro";

// keyframes locais; prefers-reduced-motion desliga tudo
const CSS = `
.mf-balanca{animation:mf-balanca 1.6s ease-in-out infinite;transform-origin:100px 230px}
.mf-pisca{animation:mf-pisca 4s infinite;transform-origin:center;transform-box:fill-box}
.mf-olha{animation:mf-olha 5s ease-in-out infinite}
.mf-boca{transform:scaleY(var(--abre,0));transform-origin:center;transform-box:fill-box;transition:transform 60ms linear}
@keyframes mf-balanca{0%,100%{transform:rotate(-3deg)}50%{transform:rotate(3deg)}}
@keyframes mf-pisca{0%,94%,100%{transform:scaleY(1)}97%{transform:scaleY(.1)}}
@keyframes mf-olha{0%,40%,100%{transform:translateX(0)}50%,65%{transform:translateX(3px)}75%,90%{transform:translateX(-3px)}}
@media (prefers-reduced-motion:reduce){.mf-balanca,.mf-pisca,.mf-olha{animation:none}.mf-boca{transition:none}}
`;

const ESPINHOS: [number, number][] = [
  [78, 70], [122, 70], [72, 120], [128, 120], [74, 170], [126, 170],
  [28, 110], [42, 140], [172, 100], [158, 130],
];

// spec 081: o Caco como mandacaru; a boca abre com o volume (--abre, 0 a 1, escrito em bocaRef)
export function MandacaruFalante({ humor, bocaRef }: { humor: Humor; bocaRef: Ref<SVGGElement> }) {
  const triste = humor === "erro";
  return (
    <svg viewBox="0 0 200 240" className="size-48" aria-hidden="true">
      <style>{CSS}</style>
      <ellipse cx="100" cy="232" rx="70" ry="6" fill="#c8a165" opacity=".5" />
      <g className={humor === "conectando" ? "mf-balanca" : undefined}>
        <g fill="#5f8a3c" stroke="#3f6226" strokeWidth="3">
          <path d="M70 90 H40 a14 14 0 0 1 -14 -14 V48 a14 14 0 0 1 28 0 V62 H70 Z" />
          <path d="M130 80 H160 a14 14 0 0 0 14 -14 V40 a14 14 0 0 0 -28 0 V52 H130 Z" />
          <rect x="66" y="30" width="68" height="200" rx="34" />
        </g>
        <path d="M100 40 V220 M83 50 V220 M117 50 V220" stroke="#4d7530" strokeWidth="2" opacity=".5" />
        <g stroke="#e9e1c4" strokeWidth="1.5" strokeLinecap="round">
          {ESPINHOS.map(([x, y]) => (
            <path key={`${x}-${y}`} d={`M${x} ${y} l${x < 100 ? -5 : 5} -3`} />
          ))}
        </g>
        {/* terno de advogado: paletó escuro, camisa branca e gravata */}
        <g strokeLinejoin="round">
          <path d="M62 134 Q64 124 80 121 H120 Q136 124 138 134 V196 a38 34 0 0 1 -76 0 Z" fill="#1f2430" stroke="#12151c" strokeWidth="3" />
          <path d="M84 121 L100 160 L116 121 Z" fill="#f7f5ef" />
          <path d="M84 121 L93 131 L100 124 L107 131 L116 121" fill="#fff" stroke="#c9c5b8" strokeWidth="1.2" />
          <path d="M96 126 H104 L102.5 133 H97.5 Z" fill="#7a1f2b" />
          <path d="M97.5 133 H102.5 L105 156 L100 163 L95 156 Z" fill="#8e2533" />
          <path d="M98 140 L104 146 M96.5 150 L103.5 157" stroke="#a8404d" strokeWidth="1.4" />
          <path d="M80 121 L92 146 L86 150 L100 168 M120 121 L108 146 L114 150 L100 168" fill="none" stroke="#353c4c" strokeWidth="2.5" />
          <path d="M117 160 l9 -2 l-1 4 Z" fill="#f7f5ef" />
          <circle cx="100" cy="182" r="2.2" fill="#0c0e13" />
          <circle cx="100" cy="196" r="2.2" fill="#0c0e13" />
        </g>
        <g transform="translate(160 22)">
          {[0, 72, 144, 216, 288].map((a) => (
            <ellipse key={a} rx="4" ry="8" cy="-7" fill="#e8708a" transform={`rotate(${a})`} />
          ))}
          <circle r="4" fill="#f4c542" />
        </g>
        <g className={humor === "ouvindo" ? "mf-olha" : undefined} fill="#2b2a1f">
          <ellipse className="mf-pisca" cx="86" cy="78" rx="6" ry="8" />
          <ellipse className="mf-pisca" cx="114" cy="78" rx="6" ry="8" />
          <circle cx="88" cy="75" r="2" fill="#fff" />
          <circle cx="116" cy="75" r="2" fill="#fff" />
        </g>
        <circle cx="78" cy="96" r="6" fill="#e8708a" opacity=".35" />
        <circle cx="122" cy="96" r="6" fill="#e8708a" opacity=".35" />
        <path
          d={triste ? "M88 110 Q100 100 112 110" : "M88 102 Q100 112 112 102"}
          stroke="#2b2a1f"
          strokeWidth="3"
          strokeLinecap="round"
          fill="none"
        />
        <g ref={bocaRef} className="mf-boca">
          <ellipse cx="100" cy="108" rx="11" ry="9" fill="#5a1f1f" />
          <ellipse cx="100" cy="113" rx="6" ry="3" fill="#d9677a" />
        </g>
      </g>
    </svg>
  );
}
