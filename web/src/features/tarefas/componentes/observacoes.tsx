import { useState, type FormEvent } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCriarObservacao, useObservacoes } from "../api/tarefas";
import { formatarPrazo, type ObservacaoTarefa } from "../rotulos";

function Lista(p: { itens?: ObservacaoTarefa[]; carregando: boolean; erro: boolean }) {
  if (p.carregando)
    return <p className="text-xs text-muted-foreground">Carregando observações...</p>;
  if (p.erro) {
    return (
      <p className="text-xs text-destructive">
        Não foi possível carregar as observações. Feche e abra de novo.
      </p>
    );
  }
  return (
    <>
      {(p.itens ?? []).map((item) => (
        <p key={item.id} className="text-xs">
          <span className="font-medium">{item.autor.nome}</span>
          <span className="text-muted-foreground">
            {" "}
            — {item.texto} · {formatarPrazo(item.criadaEm)}
          </span>
        </p>
      ))}
    </>
  );
}

function Formulario({ tarefaId }: { tarefaId: string }) {
  const [texto, setTexto] = useState("");
  const [erro, setErro] = useState<string>();
  const criar = useCriarObservacao(tarefaId);
  const enviar = (evento: FormEvent) => {
    evento.preventDefault();
    const limpo = texto.trim();
    if (limpo === "") return;
    setErro(undefined);
    criar.mutate(limpo, {
      onSuccess: () => setTexto(""),
      onError: (falha) =>
        setErro(
          falha instanceof ErroDaApi && falha.titulo !== undefined
            ? falha.titulo
            : "Não foi possível gravar a observação. Tente de novo.",
        ),
    });
  };
  return (
    <form onSubmit={enviar} className="space-y-1">
      <div className="flex gap-2">
        <Input
          name="texto"
          value={texto}
          maxLength={2000}
          placeholder="Adicionar observação..."
          className="h-8 text-xs"
          aria-label="Adicionar observação"
          onChange={(e) => setTexto(e.target.value)}
        />
        <Button className="h-8" type="submit" disabled={criar.isPending}>
          {criar.isPending ? "Enviando..." : "Enviar"}
        </Button>
      </div>
      {erro !== undefined && <p className="text-xs text-destructive">{erro}</p>}
    </form>
  );
}

export function Observacoes({ tarefaId }: { tarefaId: string }) {
  const lista = useObservacoes(tarefaId, true);
  return (
    <div className="space-y-2 border-t pt-2">
      <Lista itens={lista.data?.itens} carregando={lista.isPending} erro={lista.isError} />
      <Formulario tarefaId={tarefaId} />
    </div>
  );
}
