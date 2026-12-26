import { useId, useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { contarCaracteres, PALAVRA_MAX, PALAVRAS_MAX } from "../formatacao";

interface Props {
  nicho: string[];
  palavras: string[];
  // ausente: a pessoa só vê (atendente)
  aoMudar?: (palavras: string[]) => void;
}

// como o servidor compara (pessoa.go, palavras): sem acento nem caixa, só letras e dígitos separados por espaço
const normalizar = (palavra: string) =>
  palavra
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .toLocaleLowerCase("pt-BR")
    .split(/[^\p{L}\p{N}]+/u)
    .filter(Boolean)
    .join(" ");

// mesma régua do servidor: até 20, de 1 a 60 caracteres, sem repetir nem duplicar as do nicho
function problemaDa(palavra: string, palavras: string[], nicho: string[]): string | undefined {
  const limpa = normalizar(palavra);
  if (limpa === "") return "Escreva a palavra antes de acrescentar.";
  if (contarCaracteres(palavra.trim()) > PALAVRA_MAX) return `Até ${PALAVRA_MAX} caracteres.`;
  if (nicho.some((p) => normalizar(p) === limpa)) return "Essa já está entre as palavras fixas.";
  if (palavras.some((p) => normalizar(p) === limpa)) return "Essa palavra já está na lista.";
  if (palavras.length >= PALAVRAS_MAX) return `No máximo ${PALAVRAS_MAX} palavras.`;
  return undefined;
}

export function PalavrasDoPapel({ nicho, palavras, aoMudar }: Props) {
  return (
    <section aria-labelledby="titulo-palavras" className="space-y-2">
      <div>
        <h3 id="titulo-palavras" className="text-sm font-medium">
          Palavras que passam ao advogado
        </h3>
        <p className="text-xs text-muted-foreground">
          Quando o cliente escreve uma delas, a conversa passa para a equipe. As fixas valem para
          todo escritório de advocacia.
        </p>
      </div>
      <ul aria-label="Palavras fixas" className="flex flex-wrap gap-1.5">
        {nicho.map((palavra) => (
          <li key={palavra} className="rounded-md bg-muted px-2 py-0.5 text-xs">
            {palavra}
          </li>
        ))}
      </ul>
      <ListaDoEscritorio palavras={palavras} aoMudar={aoMudar} />
      {aoMudar !== undefined && (
        <AcrescentarPalavra palavras={palavras} nicho={nicho} aoMudar={aoMudar} />
      )}
    </section>
  );
}

function ListaDoEscritorio({ palavras, aoMudar }: Omit<Props, "nicho">) {
  if (palavras.length === 0) {
    return (
      <p className="text-xs text-muted-foreground">O escritório ainda não acrescentou palavras.</p>
    );
  }
  return (
    <ul aria-label="Palavras do escritório" className="flex flex-wrap gap-1.5">
      {palavras.map((palavra) => (
        <li
          key={palavra}
          className="flex items-center gap-1 rounded-md border border-input px-2 py-0.5 text-xs"
        >
          {palavra}
          {aoMudar !== undefined && (
            <button
              type="button"
              aria-label={`Remover ${palavra}`}
              className="text-muted-foreground hover:text-foreground"
              onClick={() => aoMudar(palavras.filter((p) => p !== palavra))}
            >
              ×
            </button>
          )}
        </li>
      ))}
    </ul>
  );
}

function AcrescentarPalavra({ palavras, nicho, aoMudar }: Required<Props>) {
  const id = useId();
  const [texto, setTexto] = useState("");
  const [problema, setProblema] = useState<string>();

  function acrescentar(evento: FormEvent) {
    evento.preventDefault();
    const achado = problemaDa(texto, palavras, nicho);
    setProblema(achado);
    if (achado !== undefined) return;
    aoMudar([...palavras, texto.trim()]);
    setTexto("");
  }

  return (
    <form onSubmit={acrescentar} className="space-y-1">
      <div className="flex gap-2">
        <Input
          aria-label="Nova palavra"
          aria-invalid={problema !== undefined}
          aria-describedby={problema !== undefined ? id : undefined}
          className="h-8 max-w-xs"
          value={texto}
          onChange={(evento) => setTexto(evento.target.value)}
        />
        <Button type="submit" variante="contorno" disabled={palavras.length >= PALAVRAS_MAX}>
          Acrescentar palavra
        </Button>
      </div>
      <AvisoDaPalavra id={id} problema={problema} total={palavras.length} />
    </form>
  );
}

// o erro fica perto do campo; sem erro, mostra quantas o escritório já usou
function AvisoDaPalavra({ id, problema, total }: { id: string; problema?: string; total: number }) {
  if (problema !== undefined) {
    return (
      <p id={id} role="alert" className="text-xs text-destructive">
        {problema}
      </p>
    );
  }
  return (
    <p id={id} className="text-xs text-muted-foreground tabular-nums">
      {total} de {PALAVRAS_MAX}
    </p>
  );
}
