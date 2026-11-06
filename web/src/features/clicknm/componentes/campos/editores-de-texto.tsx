import { useState } from "react";

import { comoLocal, comoTexto, telefoneLimpo } from "./valores";
import { ESTILO_DA_ENTRADA, type EditorProps } from "./tipos";

interface TextoProps {
  rotulo: string;
  valor: string;
  max: number;
  tipo?: "text" | "email" | "tel" | "url";
  placeholder?: string;
  limpar?: (texto: string) => string;
  aoGravar: (texto: string | null) => void;
}

// grava ao sair do campo, só se mudou; apagar tudo limpa o valor
function TextoAoSair({ limpar = (t) => t, ...p }: TextoProps) {
  const [texto, setTexto] = useState(p.valor);
  const gravar = () => {
    const limpo = limpar(texto.trim());
    if (limpo !== p.valor) p.aoGravar(limpo === "" ? null : limpo);
  };
  return (
    <input
      aria-label={p.rotulo}
      type={p.tipo ?? "text"}
      value={texto}
      maxLength={p.max}
      placeholder={p.placeholder ?? "—"}
      onChange={(e) => setTexto(e.target.value)}
      onBlur={gravar}
      className={ESTILO_DA_ENTRADA}
    />
  );
}

export function EditorTexto({ campo, valor, aoGravar }: EditorProps) {
  return (
    <TextoAoSair rotulo={campo.nome} valor={comoTexto(valor)} max={2000} aoGravar={aoGravar} />
  );
}

export function EditorTextoLongo({ campo, valor, aoGravar }: EditorProps) {
  const inicial = comoTexto(valor);
  const [texto, setTexto] = useState(inicial);
  const gravar = () => {
    const limpo = texto.trim();
    if (limpo !== inicial) aoGravar(limpo === "" ? null : limpo);
  };
  return (
    <textarea
      aria-label={campo.nome}
      value={texto}
      maxLength={100000}
      rows={3}
      placeholder="—"
      onChange={(e) => setTexto(e.target.value)}
      onBlur={gravar}
      className="w-full rounded-md border border-input bg-card px-2 py-1.5 text-[13px]"
    />
  );
}

const CONTATO = {
  email: { tipo: "email", max: 254, acao: "Escrever e-mail", link: (v: string) => `mailto:${v}` },
  telefone: { tipo: "tel", max: 24, acao: "Ligar", link: (v: string) => `tel:${v}` },
  url: { tipo: "url", max: 2000, acao: "Abrir link", link: (v: string) => v },
} as const;

// só http e https viram link: o servidor já recusa o resto, e javascript: nunca abre
const linkSeguro = (tipo: keyof typeof CONTATO, valor: string) =>
  tipo !== "url" || /^https?:\/\//i.test(valor);

export function EditorContato({ campo, valor, aoGravar }: EditorProps) {
  const tipo = campo.tipo === "email" || campo.tipo === "telefone" ? campo.tipo : "url";
  const jeito = CONTATO[tipo];
  const atual = comoTexto(valor);
  return (
    <div className="flex items-center gap-2">
      <TextoAoSair
        rotulo={campo.nome}
        valor={atual}
        tipo={jeito.tipo}
        max={jeito.max}
        placeholder={tipo === "telefone" ? "+55 e o número com DDD" : "—"}
        limpar={tipo === "telefone" ? telefoneLimpo : undefined}
        aoGravar={aoGravar}
      />
      {atual !== "" && linkSeguro(tipo, atual) && (
        <a
          href={jeito.link(atual)}
          target={tipo === "url" ? "_blank" : undefined}
          rel="noreferrer"
          className="shrink-0 text-xs text-canal-acento-texto hover:underline"
        >
          {jeito.acao}
        </a>
      )}
    </div>
  );
}

export function EditorLocal({ campo, valor, aoGravar }: EditorProps) {
  return (
    <TextoAoSair
      rotulo={campo.nome}
      valor={comoLocal(valor)?.endereco ?? ""}
      max={500}
      placeholder="Endereço"
      aoGravar={(endereco) => aoGravar(endereco === null ? null : { endereco })}
    />
  );
}
