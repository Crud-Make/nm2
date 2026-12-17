import { useEffect, useState } from "react";

import type { ModoDoPreparo } from "../../api/preparo-ia";
import { useMenosMovimento } from "./movimento";
import "./caco.css";

function Olhos({ animado }: { animado: boolean }) {
  return [84, 116].map((x) => (
    <ellipse
      key={x}
      className={animado ? "caco-olho" : undefined}
      cx={x}
      cy="64"
      rx="8"
      ry="11"
      fill="var(--caco-olho)"
    />
  ));
}

// logo oficial (public/caco.webp, 480x158) num selo redondo; o fundo branco do webp vira o disco
export function SeloDoCaco({
  animado = false,
  tamanho = 40,
}: {
  animado?: boolean;
  tamanho?: number;
}) {
  return (
    <svg
      viewBox="0 0 200 200"
      width={tamanho}
      height={tamanho}
      aria-hidden="true"
      className={animado ? "caco-flutua shrink-0" : "shrink-0"}
    >
      <circle cx="100" cy="100" r="96" fill="var(--caco-claro)" />
      <circle
        className={animado ? "caco-anel" : undefined}
        cx="100"
        cy="100"
        r="86"
        fill="none"
        stroke="var(--caco-azul)"
        strokeWidth="6"
        strokeLinecap="round"
        strokeDasharray={animado ? "120 60 40 60 160 100" : undefined}
      />
      <circle cx="100" cy="100" r="74" fill="#fff" />
      <image href="/caco.webp" x="35" y="86" width="130" height="42.8" />
      <Olhos animado={animado} />
    </svg>
  );
}

const FRASES: Record<ModoDoPreparo, string[]> = {
  resumo: ["Lendo o processo…", "Separando os pontos de atenção…", "Escrevendo o resumo…"],
  perguntas: ["Lendo o processo…", "Separando os pontos de atenção…", "Escrevendo as perguntas…"],
  livre: ["Lendo o processo…", "Entendendo o pedido…", "Escrevendo a resposta…"],
};

function useFrase(modo: ModoDoPreparo, parado: boolean) {
  const [i, setI] = useState(0);
  useEffect(() => {
    if (parado) return;
    const t = window.setInterval(() => setI((n) => Math.min(n + 1, FRASES[modo].length - 1)), 1800);
    return () => window.clearInterval(t);
  }, [modo, parado]);
  return FRASES[modo][i];
}

// estado "carregando" do Caco: o selo animado e a frase do que ele está fazendo agora
export function CacoPreparando({ modo }: { modo: ModoDoPreparo }) {
  const parado = useMenosMovimento();
  const frase = useFrase(modo, parado);
  return (
    <div
      role="status"
      aria-label="Caco preparando a audiência"
      className="flex items-center gap-4 rounded-md border border-(--caco-borda) bg-(--caco-fundo) px-4 py-4"
    >
      <SeloDoCaco animado tamanho={64} />
      <div className="min-w-0 space-y-1">
        <p className="text-sm font-semibold text-(--caco-texto)">O Caco está preparando</p>
        <p key={frase} aria-live="polite" className="caco-frase text-sm text-(--caco-suave)">
          {frase}
        </p>
      </div>
    </div>
  );
}
