import { useState } from "react";

import { useEquipe } from "../../api/arvore";
import type { Membro } from "../../api/tipos";
import { inserirMencao, quemCombina, termoDaMencao } from "./mencao";

interface Props {
  rotulo: string;
  valor: string;
  aoMudar: (texto: string) => void;
  aoMencionar: (id: string) => void;
  placeholder?: string;
}

function OpcoesDeMencao(p: { opcoes: Membro[]; aoEscolher: (m: Membro) => void }) {
  if (p.opcoes.length === 0) return null;
  return (
    <ul
      aria-label="Mencionar alguém da equipe"
      className="absolute top-full left-0 z-10 mt-1 w-56 rounded-lg border bg-card p-1 shadow-flutuante"
    >
      {p.opcoes.map((pessoa) => (
        <li key={pessoa.id}>
          <button
            type="button"
            onClick={() => p.aoEscolher(pessoa)}
            className="w-full rounded px-2 py-1 text-left text-sm hover:bg-pairar"
          >
            {pessoa.nome}
          </button>
        </li>
      ))}
    </ul>
  );
}

// "@" abre a lista da equipe; escolher troca o termo pelo nome e guarda o id
export function CampoComMencao(p: Props) {
  const equipe = useEquipe();
  const [cursor, setCursor] = useState(0);
  const termo = termoDaMencao(p.valor, cursor);
  const opcoes = termo !== undefined && equipe.data ? quemCombina(equipe.data, termo.termo) : [];
  function escolher(pessoa: Membro) {
    if (termo === undefined) return;
    const r = inserirMencao(p.valor, termo.inicio, cursor, pessoa.nome);
    p.aoMudar(r.texto);
    p.aoMencionar(pessoa.id);
    setCursor(r.cursor);
  }
  return (
    <div className="relative">
      <textarea
        aria-label={p.rotulo}
        rows={2}
        maxLength={10000}
        value={p.valor}
        placeholder={p.placeholder}
        onChange={(e) => {
          p.aoMudar(e.target.value);
          setCursor(e.target.selectionStart);
        }}
        onSelect={(e) => setCursor(e.currentTarget.selectionStart)}
        className="max-h-40 min-h-16 w-full resize-y rounded-md border bg-background px-3 py-2 text-sm"
      />
      <OpcoesDeMencao opcoes={opcoes} aoEscolher={escolher} />
    </div>
  );
}
