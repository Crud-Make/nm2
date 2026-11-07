import { useState, type FormEvent, type ReactNode } from "react";

import { Button } from "../button";
import { Perguntas } from "./perguntas";
import { primeiraFaltando, type PerguntaDaPagina, type Respostas } from "./respostas";

interface Props {
  nome: string;
  descricao?: string;
  perguntas: readonly PerguntaDaPagina[];
  textoBotao: string;
  enviando?: boolean;
  // o erro que o servidor mandou para uma pergunta (422 com o id)
  erro?: { perguntaId: string; texto: string };
  // o que vai entre as perguntas e o botão (isca, erro geral)
  extra?: ReactNode;
  aoEnviar: (respostas: Respostas) => void;
}

// o formulário preenchível: título, perguntas e botão; confere as obrigatórias antes de enviar
export function FolhaDoFormulario(p: Props) {
  const [respostas, setRespostas] = useState<Respostas>({});
  const [faltando, setFaltando] = useState<string>();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const falta = primeiraFaltando(p.perguntas, respostas);
    setFaltando(falta);
    if (falta !== undefined) return document.getElementById(falta)?.focus();
    p.aoEnviar(respostas);
  };
  const local =
    faltando === undefined ? undefined : { perguntaId: faltando, texto: "Responda esta pergunta." };
  return (
    <form noValidate onSubmit={enviar} className="flex flex-col gap-6">
      <header className="flex flex-col gap-2">
        <h1 className="text-xl font-semibold">{p.nome}</h1>
        {p.descricao !== undefined && p.descricao !== "" && (
          <p className="text-sm whitespace-pre-line text-muted-foreground">{p.descricao}</p>
        )}
      </header>
      <Perguntas
        perguntas={p.perguntas}
        respostas={respostas}
        erro={local ?? p.erro}
        aoMudar={(id, valor) => setRespostas((atual) => ({ ...atual, [id]: valor }))}
      />
      {p.extra}
      <Button type="submit" className="h-12 w-full text-base" disabled={p.enviando === true}>
        {p.enviando === true ? "Enviando…" : p.textoBotao}
      </Button>
    </form>
  );
}
