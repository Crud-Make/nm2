import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCriarTarefaDaPromessa } from "../api/ligacoes";

// fim do dia escolhido, no fuso de quem usa
export function prazoDoDia(data: string): string | undefined {
  return data === "" ? undefined : new Date(`${data}T23:59:00`).toISOString();
}

interface Props {
  promessa: string;
}

// a IA sugere; a tarefa só nasce no clique de quem leu o parecer
export function SugerirTarefa({ promessa }: Props) {
  const [aberto, setAberto] = useState(false);
  const [criada, setCriada] = useState(false);
  if (criada) return <p className="mt-1 text-xs text-marca-texto">Tarefa criada</p>;
  if (!aberto) {
    return (
      <Button variante="fantasma" className="mt-1 h-7 px-2 text-xs" onClick={() => setAberto(true)}>
        Criar tarefa
      </Button>
    );
  }
  return (
    <FormularioDaTarefa
      promessa={promessa}
      aoCriar={() => setCriada(true)}
      aoCancelar={() => setAberto(false)}
    />
  );
}

function FormularioDaTarefa(p: { promessa: string; aoCriar: () => void; aoCancelar: () => void }) {
  const criar = useCriarTarefaDaPromessa();
  const [descricao, setDescricao] = useState(p.promessa);
  const [data, setData] = useState("");
  const [chave] = useState(() => crypto.randomUUID());
  const enviar = () =>
    criar.mutate(
      { descricao: descricao.trim(), prazo: prazoDoDia(data), chave },
      { onSuccess: p.aoCriar },
    );
  return (
    <div className="mt-1.5 space-y-2">
      <Input
        aria-label="Descrição da tarefa"
        value={descricao}
        maxLength={500}
        onChange={(e) => setDescricao(e.target.value)}
      />
      <Input
        aria-label="Prazo da tarefa"
        type="date"
        value={data}
        onChange={(e) => setData(e.target.value)}
      />
      {criar.isError && (
        <p className="text-xs text-destructive">Não consegui criar a tarefa. Tente de novo.</p>
      )}
      <Acoes
        pronto={descricao.trim() !== "" && !criar.isPending}
        criando={criar.isPending}
        aoCriar={enviar}
        aoCancelar={p.aoCancelar}
      />
    </div>
  );
}

function Acoes(p: {
  pronto: boolean;
  criando: boolean;
  aoCriar: () => void;
  aoCancelar: () => void;
}) {
  return (
    <div className="flex gap-2">
      <Button className="h-7 px-2 text-xs" disabled={!p.pronto} onClick={p.aoCriar}>
        {p.criando ? "Criando…" : "Criar"}
      </Button>
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={p.aoCancelar}>
        Cancelar
      </Button>
    </div>
  );
}
