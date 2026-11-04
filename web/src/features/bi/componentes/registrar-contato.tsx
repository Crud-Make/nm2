import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { useRegistrarContato } from "../api/pos-venda";
import { CANAL, type Canal, type Motivo } from "../pos-venda";

export interface Alvo {
  clienteId: string;
  nome: string;
  motivo: Motivo;
  ocasiao: string;
}

function mensagemDoErro(erro: unknown): string {
  // índice único (cliente, ocasião): alguém já falou com a pessoa (spec 039, item 19)
  if (ehStatus(erro, 409)) return "Alguém do escritório já registrou este contato.";
  return "Não foi possível registrar o contato. Tente de novo.";
}

interface CamposProps {
  id: string;
  canal: Canal;
  setCanal: (c: Canal) => void;
  observacao: string;
  setObservacao: (o: string) => void;
}

function Campos({ id, canal, setCanal, observacao, setObservacao }: CamposProps) {
  return (
    <>
      <div className="space-y-1.5">
        <Label htmlFor={`${id}-canal`} className="text-xs text-muted-foreground">
          Como falou
        </Label>
        <select
          id={`${id}-canal`}
          value={canal}
          onChange={(e) => setCanal(e.target.value as Canal)}
          className="h-9 w-full rounded-md border border-input bg-card px-2 text-sm"
        >
          {(Object.keys(CANAL) as Canal[]).map((c) => (
            <option key={c} value={c}>
              {CANAL[c]}
            </option>
          ))}
        </select>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor={`${id}-obs`} className="text-xs text-muted-foreground">
          O que ficou dessa conversa (opcional)
        </Label>
        <textarea
          id={`${id}-obs`}
          rows={3}
          value={observacao}
          onChange={(e) => setObservacao(e.target.value)}
          placeholder="Ex.: disse que o valor caiu certo e perguntou sobre a irmã dela."
          className="w-full resize-none rounded-md border border-input bg-card p-2 text-sm"
        />
      </div>
    </>
  );
}

function Rodape(p: { erro: unknown; enviando: boolean; aoFechar: () => void }) {
  return (
    <>
      {p.erro !== null && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(p.erro)}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="contorno" className="h-8" onClick={p.aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" className="h-8" disabled={p.enviando}>
          {p.enviando ? "Registrando…" : "Registrar"}
        </Button>
      </div>
    </>
  );
}

// não envia nada: é a pessoa dizendo ao sistema "eu já falei com ela"
export function RegistrarContato({ alvo, aoFechar }: { alvo: Alvo; aoFechar: () => void }) {
  const registrar = useRegistrarContato();
  const [canal, setCanal] = useState<Canal>("whatsapp");
  const [observacao, setObservacao] = useState("");
  const id = `contato-${alvo.clienteId}`;
  const salvar = () =>
    registrar.mutate(
      {
        clienteId: alvo.clienteId,
        motivo: alvo.motivo,
        ocasiao: alvo.ocasiao,
        canal,
        observacao: observacao.trim() === "" ? null : observacao.trim(),
      },
      { onSuccess: aoFechar },
    );
  return (
    <form
      aria-label={`Registrar contato com ${alvo.nome}`}
      className="space-y-3 rounded-md border bg-card p-3"
      onSubmit={(e) => {
        e.preventDefault();
        salvar();
      }}
    >
      <Campos
        id={id}
        canal={canal}
        setCanal={setCanal}
        observacao={observacao}
        setObservacao={setObservacao}
      />
      <Rodape
        erro={registrar.isError ? registrar.error : null}
        enviando={registrar.isPending}
        aoFechar={aoFechar}
      />
    </form>
  );
}
