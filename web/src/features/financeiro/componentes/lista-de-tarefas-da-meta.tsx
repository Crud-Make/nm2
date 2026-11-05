import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { dinheiro } from "../formatacao";

export interface LinhaDaTarefa {
  chave: string;
  id?: string;
  responsavelId: string;
  descricao: string;
  centavos: number | null;
}

export interface Pessoa {
  id: string;
  nome: string;
}

const SUGESTOES = [
  "Cobrar as parcelas em atraso",
  "Confirmar os comprovantes do WhatsApp",
  "Fechar novos contratos de honorários",
  "Ligar para quem vence nesta semana",
];

// só os dígitos digitados, lidos como centavos: sem float no meio
export const centavosDe = (texto: string) => Number(texto.replace(/\D/g, "").slice(0, 15) || "0");

export function novaLinha(descricao = ""): LinhaDaTarefa {
  return { chave: crypto.randomUUID(), responsavelId: "", descricao, centavos: null };
}

function Responsavel(p: {
  valor: string;
  equipe: readonly Pessoa[];
  aoMudar: (v: string) => void;
}) {
  return (
    <select
      aria-label="Responsável"
      className="h-9 rounded-lg border border-input bg-card px-2 text-sm"
      value={p.valor}
      onChange={(e) => p.aoMudar(e.target.value)}
    >
      <option value="">Sem responsável</option>
      {p.equipe.map((pessoa) => (
        <option key={pessoa.id} value={pessoa.id}>
          {pessoa.nome}
        </option>
      ))}
    </select>
  );
}

function Linha(p: {
  l: LinhaDaTarefa;
  equipe: readonly Pessoa[];
  mudar: (parte: Partial<LinhaDaTarefa>) => void;
  remover: () => void;
}) {
  const { l } = p;
  return (
    <li className="grid items-center gap-2 rounded-lg border p-2 sm:grid-cols-[10rem_minmax(0,1fr)_8rem_auto]">
      <Responsavel
        valor={l.responsavelId}
        equipe={p.equipe}
        aoMudar={(v) => p.mudar({ responsavelId: v })}
      />
      <Input
        aria-label="O que essa pessoa vai fazer"
        className="h-9"
        maxLength={500}
        placeholder="O que essa pessoa vai fazer"
        value={l.descricao}
        onChange={(e) => p.mudar({ descricao: e.target.value })}
      />
      <Input
        aria-label="Valor esperado"
        inputMode="numeric"
        className="h-9 tabular-nums"
        placeholder="R$ (opcional)"
        value={l.centavos === null ? "" : dinheiro(l.centavos)}
        onChange={(e) => p.mudar({ centavos: centavosDe(e.target.value) || null })}
      />
      <Button variante="fantasma" className="h-9 px-2 text-xs" onClick={p.remover}>
        Remover
      </Button>
    </li>
  );
}

function Acrescentar({
  linhas,
  aoMudar,
}: {
  linhas: readonly LinhaDaTarefa[];
  aoMudar: (l: LinhaDaTarefa[]) => void;
}) {
  const cheia = linhas.length >= 50;
  const sugestoes = SUGESTOES.filter((s) => !linhas.some((l) => l.descricao === s));
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button
        variante="contorno"
        className="h-8"
        disabled={cheia}
        onClick={() => aoMudar([...linhas, novaLinha()])}
      >
        Adicionar tarefa
      </Button>
      {sugestoes.map((s) => (
        <Button
          key={s}
          variante="fantasma"
          className="h-8 border border-dashed px-2 text-xs"
          disabled={cheia}
          onClick={() => aoMudar([...linhas, novaLinha(s)])}
        >
          + {s}
        </Button>
      ))}
    </div>
  );
}

// quem faz o quê: a lista como ficou na tela vai inteira no salvar (spec 038, item 19)
export function ListaDeTarefasDaMeta(p: {
  linhas: readonly LinhaDaTarefa[];
  equipe: readonly Pessoa[];
  aoMudar: (linhas: LinhaDaTarefa[]) => void;
}) {
  const mudar = (chave: string, parte: Partial<LinhaDaTarefa>) =>
    p.aoMudar(p.linhas.map((l) => (l.chave === chave ? { ...l, ...parte } : l)));
  return (
    <div className="flex flex-col gap-2">
      <p className="text-sm font-medium">Quem faz o quê</p>
      {p.linhas.length === 0 ? (
        <p className="text-xs text-muted-foreground">
          Nenhuma tarefa ainda. Adicione uma ou comece por uma sugestão abaixo.
        </p>
      ) : (
        <ul className="flex flex-col gap-2">
          {p.linhas.map((l) => (
            <Linha
              key={l.chave}
              l={l}
              equipe={p.equipe}
              mudar={(parte) => mudar(l.chave, parte)}
              remover={() => p.aoMudar(p.linhas.filter((x) => x.chave !== l.chave))}
            />
          ))}
        </ul>
      )}
      <Acrescentar linhas={p.linhas} aoMudar={p.aoMudar} />
    </div>
  );
}
