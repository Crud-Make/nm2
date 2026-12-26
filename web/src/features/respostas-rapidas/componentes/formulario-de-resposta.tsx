import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import type { RespostaRapida } from "../api/respostas";
import { camposDe, type Campos } from "../campos";
import { useSalvar } from "./use-salvar";

const CAMPO =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

interface Props {
  // sem resposta: criar; com resposta: editar
  resposta?: RespostaRapida;
  gestor: boolean;
  aoFechar: () => void;
}

export function FormularioDeResposta({ resposta, gestor, aoFechar }: Props) {
  const [campos, setCampos] = useState<Campos>(() => camposDe(resposta));
  const [compartilhada, setCompartilhada] = useState(false);
  const salvar = useSalvar(resposta, aoFechar);
  const mudar = (campo: keyof Campos) => (valor: string) =>
    setCampos({ ...campos, [campo]: valor });
  function enviar(evento: FormEvent) {
    evento.preventDefault();
    salvar.salvar(campos, compartilhada);
  }
  const id = resposta?.id ?? "nova";
  return (
    <form
      onSubmit={enviar}
      aria-label={resposta === undefined ? "Nova resposta rápida" : `Editar ${resposta.titulo}`}
      className="max-w-xl space-y-3 py-3"
    >
      <Campo id={`${id}-titulo`} rotulo="Título" valor={campos.titulo} aoMudar={mudar("titulo")} />
      <Campo
        id={`${id}-atalho`}
        rotulo="Atalho (opcional)"
        valor={campos.atalho}
        aoMudar={mudar("atalho")}
        dica="Digite / e o atalho no campo de resposta para achar esta resposta."
      />
      <TextoDaResposta id={`${id}-texto`} valor={campos.texto} aoMudar={mudar("texto")} />
      {gestor && resposta === undefined && (
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={compartilhada}
            onChange={(e) => setCompartilhada(e.target.checked)}
          />
          Do escritório (todos da equipe usam)
        </label>
      )}
      <Rodape erro={salvar.erro} pendente={salvar.pendente} aoFechar={aoFechar} />
    </form>
  );
}

function Rodape(p: { erro: string | undefined; pendente: boolean; aoFechar: () => void }) {
  return (
    <>
      {p.erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {p.erro}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={p.pendente}>
          {p.pendente ? "Salvando…" : "Salvar resposta"}
        </Button>
        <Button variante="fantasma" onClick={p.aoFechar}>
          Cancelar
        </Button>
      </div>
    </>
  );
}

interface PropsDoCampo {
  id: string;
  rotulo: string;
  valor: string;
  aoMudar: (valor: string) => void;
  dica?: string;
}

function Campo({ id, rotulo, valor, aoMudar, dica }: PropsDoCampo) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{rotulo}</Label>
      <Input id={id} value={valor} onChange={(e) => aoMudar(e.target.value)} />
      {dica !== undefined && <p className="text-xs text-muted-foreground">{dica}</p>}
    </div>
  );
}

function TextoDaResposta({ id, valor, aoMudar }: Omit<PropsDoCampo, "rotulo" | "dica">) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>Texto</Label>
      <textarea
        id={id}
        rows={5}
        maxLength={4096}
        className={CAMPO}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
      <p className="text-xs text-muted-foreground">
        Use {"{{nome}}"} ou {"{{primeiro_nome}}"} onde entra o nome do cliente.
      </p>
    </div>
  );
}
