import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { enviarCapa } from "../api/anexos";
import { useCriarConversa, type ConversaChat } from "../api/chat";
import { montarCorpo } from "../corpo";
import { textoDoErro } from "../formatacao";
import type { Pessoa } from "../pessoas";
import { CampoDaCapa } from "./capa";

const CAMPO = "mt-1.5";

function Participantes({ pessoas }: { pessoas: Pessoa[] }) {
  if (pessoas.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">Ninguém mais na equipe.</p>
    );
  }
  return (
    <ul className="max-h-40 space-y-1 overflow-y-auto">
      {pessoas.map((pessoa) => (
        <li key={pessoa.id}>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" name="participante" value={pessoa.id} />
            {pessoa.nome}
          </label>
        </li>
      ))}
    </ul>
  );
}

function Prioridade() {
  return (
    <Label className="text-xs text-muted-foreground">
      Prioridade
      <select
        name="prioridade"
        defaultValue="normal"
        className="mt-1.5 h-10 w-full rounded-lg border border-input bg-card px-3 text-sm"
      >
        <option value="normal">Normal</option>
        <option value="importante">Importante</option>
        <option value="urgente">Urgente</option>
      </select>
    </Label>
  );
}

function Temporario(p: {
  ligado: boolean;
  aoMudar: (ligado: boolean) => void;
}) {
  return (
    <>
      <label className="flex items-center justify-between text-sm">
        Grupo temporário
        <input
          type="checkbox"
          name="temporario"
          value="1"
          checked={p.ligado}
          onChange={(e) => p.aoMudar(e.target.checked)}
        />
      </label>
      {p.ligado && (
        <Label className="text-xs text-muted-foreground">
          Encerra em
          <Input name="encerraEm" type="datetime-local" className={CAMPO} />
        </Label>
      )}
    </>
  );
}

function CamposDoGrupo(p: {
  pessoas: Pessoa[];
  temporario: boolean;
  aoTemporario: (v: boolean) => void;
}) {
  return (
    <>
      <div className="text-xs text-muted-foreground">
        <p>Participantes *</p>
        <div className="mt-1.5 font-normal text-foreground">
          <Participantes pessoas={p.pessoas} />
        </div>
      </div>
      <Prioridade />
      <Temporario ligado={p.temporario} aoMudar={p.aoTemporario} />
    </>
  );
}

function CamposDoCanal(p: {
  pessoas: Pessoa[];
  publico: boolean;
  aoPublico: (v: boolean) => void;
}) {
  return (
    <>
      <label className="flex items-center justify-between gap-3 rounded-lg border p-3 text-sm">
        <span>
          <span className="font-medium">Canal público</span>
          <span className="block text-xs text-muted-foreground">
            Toda a equipe entra automaticamente
          </span>
        </span>
        <input
          type="checkbox"
          checked={p.publico}
          onChange={(e) => p.aoPublico(e.target.checked)}
        />
      </label>
      {!p.publico && (
        <div className="text-xs text-muted-foreground">
          <p>Quem participa</p>
          <div className="mt-1.5 font-normal text-foreground">
            <Participantes pessoas={p.pessoas} />
          </div>
        </div>
      )}
    </>
  );
}

function NomeEDescricao({ grupo }: { grupo: boolean }) {
  return (
    <>
      <Label className="text-xs text-muted-foreground">
        {grupo ? "Nome do grupo *" : "Nome do canal *"}
        <Input
          name="nome"
          autoFocus
          maxLength={120}
          className={CAMPO}
          placeholder={
            grupo ? "Ex: Audiência — Processo 0055837" : "Ex: Previdenciário"
          }
        />
      </Label>
      <Label className="text-xs text-muted-foreground">
        Descrição (opcional)
        <textarea
          name="descricao"
          maxLength={2000}
          placeholder={grupo ? "Objetivo do grupo" : "Sobre o que é este canal"}
          className="mt-1.5 min-h-16 w-full rounded-lg border border-input bg-card px-3 py-2 text-sm"
        />
      </Label>
    </>
  );
}

// a capa vai depois de criar (PUT .../capa); se falhar, a conversa abre e troca-se pelo painel
function comCapa(
  conversa: ConversaChat,
  capa: File | undefined,
): Promise<ConversaChat> {
  if (capa === undefined) return Promise.resolve(conversa);
  return enviarCapa(conversa.id, capa).catch(() => conversa);
}

function useFormulario(p: {
  tipo: "grupo" | "canal";
  pessoas: Pessoa[];
  aoCriar: (c: ConversaChat) => void;
}) {
  const criar = useCriarConversa();
  const [publico, setPublico] = useState(true);
  const [temporario, setTemporario] = useState(false);
  const [erro, setErro] = useState<string>();
  const [capa, setCapa] = useState<File>();
  const enviar = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const corpo = montarCorpo(
      p.tipo,
      new FormData(e.currentTarget),
      publico,
      p.pessoas.map((n) => n.id),
    );
    if (typeof corpo === "string") {
      setErro(corpo);
      return;
    }
    criar.mutate(corpo, {
      onSuccess: (conversa) => void comCapa(conversa, capa).then(p.aoCriar),
      onError: (falha) =>
        setErro(
          textoDoErro(
            falha,
            "Não foi possível criar a conversa. Tente de novo.",
          ),
        ),
    });
  };
  return {
    grupo: p.tipo === "grupo",
    publico,
    setPublico,
    temporario,
    setTemporario,
    erro,
    setCapa,
    enviar,
    ocupado: criar.isPending,
  };
}

function Rodape(p: { grupo: boolean; ocupado: boolean; aoFechar: () => void }) {
  return (
    <div className="flex justify-end gap-2">
      <Button variante="contorno" onClick={p.aoFechar}>
        Cancelar
      </Button>
      <Button type="submit" disabled={p.ocupado}>
        {p.ocupado ? "Criando..." : p.grupo ? "Criar grupo" : "Criar canal"}
      </Button>
    </div>
  );
}

export function Formulario(p: {
  tipo: "grupo" | "canal";
  pessoas: Pessoa[];
  aoCriar: (c: ConversaChat) => void;
  aoFechar: () => void;
}) {
  const f = useFormulario(p);
  return (
    <form className="space-y-3" onSubmit={f.enviar}>
      <NomeEDescricao grupo={f.grupo} />
      <CampoDaCapa aoEscolher={f.setCapa} />
      {f.grupo ? (
        <CamposDoGrupo
          pessoas={p.pessoas}
          temporario={f.temporario}
          aoTemporario={f.setTemporario}
        />
      ) : (
        <CamposDoCanal
          pessoas={p.pessoas}
          publico={f.publico}
          aoPublico={f.setPublico}
        />
      )}
      {f.erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {f.erro}
        </p>
      )}
      <Rodape grupo={f.grupo} ocupado={f.ocupado} aoFechar={p.aoFechar} />
    </form>
  );
}
