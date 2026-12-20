import { cn } from "cn";
import { useState } from "react";

import "./caco.css";

// o monte com o cacto da logo do Caco, em vetor (cópia local: uma feature não importa o app)
export function MarcaDoCaco(p: { className?: string; pensando?: boolean }) {
  return (
    <svg
      viewBox="0 0 24 24"
      className={cn("shrink-0", p.pensando && "cc-marca-pensando", p.className)}
      aria-hidden
    >
      <path d="M2 21C2 11 6.5 3 12 3s10 8 10 18Z" fill="var(--cc-verde)" />
      <path d="M2.6 21c2-1.6 5.6-2.6 9.4-2.6s7.4 1 9.4 2.6Z" fill="var(--cc-laranja)" />
      <path
        className="cc-cacto"
        d="M12 18.5V8.5M12 14.5H9.5a1 1 0 0 1-1-1v-2.5M12 12.5h2.5a1 1 0 0 0 1-1V9.5"
        stroke="#fff"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
    </svg>
  );
}

// avatar redondo do Caco ao lado das mensagens dele
export function AvatarDoCaco({ pensando }: { pensando?: boolean }) {
  return (
    <span className="grid size-7 shrink-0 place-items-center rounded-full border border-(--cc-verde-borda) bg-card">
      <MarcaDoCaco className="size-4.5" pensando={pensando} />
    </span>
  );
}

// logo do cabeçalho: entra uma vez, balança de leve parada, reage ao mouse, pula no clique e
// "pensa" enquanto o Caco responde; tudo em CSS, parado com prefers-reduced-motion (caco.css)
export function LogoDoCaco({ pensando }: { pensando: boolean }) {
  const [pulo, setPulo] = useState(0);
  return (
    <button
      type="button"
      aria-label="Caco"
      data-pulo={pulo === 0 ? undefined : "1"}
      data-pensando={pensando ? "1" : undefined}
      onClick={() => setPulo((n) => n + 1)}
      onAnimationEnd={(e) => e.animationName === "cc-pula" && setPulo(0)}
      className="cc-logo-botao rounded-md p-0.5 outline-none focus-visible:ring-2 focus-visible:ring-(--cc-azul)"
    >
      <img
        src="/caco.webp"
        alt="Caco"
        className="cc-logo h-7 w-auto select-none"
        draggable={false}
      />
    </button>
  );
}
