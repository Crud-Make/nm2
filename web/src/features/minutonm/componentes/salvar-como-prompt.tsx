import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import type { Modo } from "../api/minutas";
import { useSalvarPrompt } from "../api/prompts";
import { RodapeDoPrompt } from "./formulario-do-prompt";

interface Props {
  texto: string;
  modo: Modo;
}

// guarda a instrução atual, com o modo, para usar depois no "/" (spec 056, item 20)
export function SalvarComoPrompt({ texto, modo }: Props) {
  const [aberto, setAberto] = useState(false);
  const [salvo, setSalvo] = useState<string | null>(null);
  if (!aberto) {
    return (
      <div className="flex flex-wrap items-center gap-2">
        <Button
          variante="contorno"
          disabled={texto.trim() === ""}
          onClick={() => {
            setSalvo(null);
            setAberto(true);
          }}
        >
          Salvar como prompt
        </Button>
        {salvo !== null && (
          <p role="status" className="text-sm text-muted-foreground">
            Prompt "{salvo}" salvo. Digite "/" para usar.
          </p>
        )}
      </div>
    );
  }
  return (
    <FormularioRapido
      texto={texto}
      modo={modo}
      aoFechar={(nome) => {
        setSalvo(nome);
        setAberto(false);
      }}
    />
  );
}

type PropsDoFormulario = Props & { aoFechar: (salvo: string | null) => void };

// só o nome e se a equipe vê; o escritório se escolhe na aba Prompts
function useFormularioRapido({ texto, modo, aoFechar }: PropsDoFormulario) {
  const salvar = useSalvarPrompt();
  const [nome, setNome] = useState("");
  const [equipe, setEquipe] = useState(false);
  const [chave] = useState(() => crypto.randomUUID());
  const pode = nome.trim() !== "" && !salvar.isPending;
  const enviar = () => {
    const escopo = equipe ? "compartilhado" : "meu";
    const entrada = {
      nome: nome.trim(),
      texto: texto.trim(),
      modo,
      escopo,
    } as const;
    if (pode)
      salvar.mutate({ entrada, chave }, { onSuccess: (p) => aoFechar(p.nome) });
  };
  return { salvar, nome, setNome, equipe, setEquipe, pode, enviar };
}

function FormularioRapido(props: PropsDoFormulario) {
  const { salvar, nome, setNome, equipe, setEquipe, pode, enviar } =
    useFormularioRapido(props);
  const aoFechar = props.aoFechar;
  return (
    <div className="space-y-2 rounded-lg border border-border p-3">
      <div className="space-y-1">
        <Label htmlFor="nome-do-prompt-novo">Nome do prompt</Label>
        <Input
          id="nome-do-prompt-novo"
          maxLength={80}
          placeholder="Inicial de alimentos"
          value={nome}
          onChange={(e) => setNome(e.target.value)}
          onKeyDown={(e) => {
            // está dentro do formulário do pedido: Enter salva o prompt, não gera a minuta
            if (e.key !== "Enter") return;
            e.preventDefault();
            enviar();
          }}
        />
      </div>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={equipe}
          onChange={(e) => setEquipe(e.target.checked)}
        />
        Compartilhar com a equipe
      </label>
      <RodapeDoPrompt
        salvar={salvar}
        pode={pode}
        aoSalvar={enviar}
        aoCancelar={() => aoFechar(null)}
      />
    </div>
  );
}
