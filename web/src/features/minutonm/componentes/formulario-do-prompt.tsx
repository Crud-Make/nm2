import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import type { Modo } from "../api/minutas";
import {
  useSalvarPrompt,
  type EscopoDoPrompt,
  type PromptMinuta,
} from "../api/prompts";
import { NOMES_DO_MODO } from "../formatacao";
import { mensagemDoPrompt, NOMES_DO_ESCOPO } from "../formatacao-da-biblioteca";

interface Props {
  // sem prompt cria; com prompt edita
  prompt?: PromptMinuta;
  // o escopo "do escritório" só aparece para gestor e admin
  gestor: boolean;
  aoTerminar: () => void;
}

const MODOS: Modo[] = ["minuta", "analise", "chat"];

function escoposDe(
  gestor: boolean,
  atual: EscopoDoPrompt | undefined,
): EscopoDoPrompt[] {
  const escopos: EscopoDoPrompt[] = ["meu", "compartilhado"];
  return gestor || atual === "escritorio"
    ? [...escopos, "escritorio"]
    : escopos;
}

function useFormulario({ prompt, aoTerminar }: Omit<Props, "gestor">) {
  const salvar = useSalvarPrompt();
  const [chave] = useState(() => crypto.randomUUID());
  const [nome, setNome] = useState(prompt?.nome ?? "");
  const [texto, setTexto] = useState(prompt?.texto ?? "");
  const [modo, setModo] = useState<Modo>(prompt?.modo ?? "minuta");
  const [escopo, setEscopo] = useState<EscopoDoPrompt>(prompt?.escopo ?? "meu");
  const pode = nome.trim() !== "" && texto.trim() !== "" && !salvar.isPending;
  const enviar = () => {
    const entrada = { nome: nome.trim(), texto: texto.trim(), modo, escopo };
    if (pode)
      salvar.mutate(
        { id: prompt?.id, entrada, chave },
        { onSuccess: aoTerminar },
      );
  };
  const campos = {
    nome,
    setNome,
    texto,
    setTexto,
    modo,
    setModo,
    escopo,
    setEscopo,
  };
  return { salvar, pode, enviar, ...campos };
}

export function FormularioDoPrompt({ prompt, gestor, aoTerminar }: Props) {
  const f = useFormulario({ prompt, aoTerminar });
  return (
    <form
      className="max-w-2xl space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        f.enviar();
      }}
    >
      <NomeETexto f={f} />
      <Escolha
        rotulo="Modo"
        opcoes={MODOS.map((m) => [m, NOMES_DO_MODO[m]])}
        atual={f.modo}
        aoMudar={f.setModo}
      />
      <Escolha
        rotulo="Quem usa"
        opcoes={escoposDe(gestor, prompt?.escopo).map((e) => [
          e,
          NOMES_DO_ESCOPO[e],
        ])}
        atual={f.escopo}
        aoMudar={f.setEscopo}
      />
      <RodapeDoPrompt salvar={f.salvar} pode={f.pode} aoCancelar={aoTerminar} />
    </form>
  );
}

function NomeETexto({ f }: { f: ReturnType<typeof useFormulario> }) {
  return (
    <>
      <div className="space-y-1">
        <Label htmlFor="nome-do-prompt">Nome</Label>
        <Input
          id="nome-do-prompt"
          maxLength={80}
          value={f.nome}
          onChange={(e) => f.setNome(e.target.value)}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor="texto-do-prompt">Texto</Label>
        <textarea
          id="texto-do-prompt"
          maxLength={4000}
          rows={6}
          className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
          value={f.texto}
          onChange={(e) => f.setTexto(e.target.value)}
        />
      </div>
    </>
  );
}

interface PropsDoRodape {
  salvar: ReturnType<typeof useSalvarPrompt>;
  pode: boolean;
  aoCancelar: () => void;
  // sem aoSalvar, o botão envia o formulário
  aoSalvar?: () => void;
}

// erro perto do botão, "Salvar prompt" e "Cancelar"; vale também para o "Salvar como prompt" da caixa
export function RodapeDoPrompt({
  salvar,
  pode,
  aoCancelar,
  aoSalvar,
}: PropsDoRodape) {
  return (
    <>
      {salvar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoPrompt(salvar.error)}
        </p>
      )}
      <div className="flex gap-2">
        <Button
          type={aoSalvar === undefined ? "submit" : "button"}
          disabled={!pode}
          onClick={aoSalvar}
        >
          {salvar.isPending ? "Salvando…" : "Salvar prompt"}
        </Button>
        <Button variante="fantasma" onClick={aoCancelar}>
          Cancelar
        </Button>
      </div>
    </>
  );
}

function Escolha<T extends string>(p: {
  rotulo: string;
  opcoes: [T, string][];
  atual: T;
  aoMudar: (valor: T) => void;
}) {
  return (
    <fieldset className="space-y-1">
      <legend className="mb-1 text-sm font-medium">{p.rotulo}</legend>
      <div className="flex flex-wrap gap-4">
        {p.opcoes.map(([valor, rotulo]) => (
          <label key={valor} className="flex items-center gap-2 text-sm">
            <input
              type="radio"
              checked={valor === p.atual}
              onChange={() => p.aoMudar(valor)}
            />
            {rotulo}
          </label>
        ))}
      </div>
    </fieldset>
  );
}
