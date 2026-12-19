import { useId, useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useTrocarChave, type Chave } from "../api/chaves";
import { erroAoSalvar, estadoEmFrase } from "../formatacao";

// o Google pede os dois valores juntos; sem teste no provedor, passa a valer quando o servidor reinicia
export function ChaveDoGoogle({ chaves }: { chaves: Chave[] }) {
  const pendente = chaves.find((c) => c.estado !== "configurada");
  const idCampo = useId();
  const segredoCampo = useId();
  const [clienteId, setClienteId] = useState("");
  const [segredo, setSegredo] = useState("");
  const trocarId = useTrocarChave("google_client_id");
  const trocarSegredo = useTrocarChave("google_client_secret");
  const [estado, setEstado] = useState<"parado" | "salvando" | "salvo" | { erro: unknown }>(
    "parado",
  );
  if (chaves.length === 0) return null;
  const configurado = chaves.every((c) => c.estado === "configurada");
  const aoEnviar = async (evento: FormEvent) => {
    evento.preventDefault();
    setEstado("salvando");
    try {
      await trocarId.mutateAsync(clienteId.trim());
      await trocarSegredo.mutateAsync(segredo.trim());
      setClienteId("");
      setSegredo("");
      setEstado("salvo");
    } catch (erro) {
      setEstado({ erro });
    }
  };
  const vazio = clienteId.trim() === "" || segredo.trim() === "";
  return (
    <li className="space-y-3 py-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="text-sm font-semibold">
          Google <span className="font-normal text-muted-foreground">— Gmail, Drive e Agenda</span>
        </h2>
        <span
          className={configurado ? "text-sm font-medium" : "text-sm font-medium text-destructive"}
        >
          {configurado ? "Configurada" : pendente ? estadoEmFrase(pendente) : "Faltando"}
        </span>
      </div>
      <p className="text-sm text-muted-foreground">
        Serve para conectar o Gmail e o Drive do escritório. Vale depois que o servidor reiniciar,
        na próxima atualização.
      </p>
      <form onSubmit={(e) => void aoEnviar(e)} className="space-y-2">
        <div className="space-y-1.5">
          <Label htmlFor={idCampo}>ID do cliente</Label>
          <Input
            id={idCampo}
            autoComplete="off"
            spellCheck={false}
            value={clienteId}
            onChange={(e) => setClienteId(e.target.value)}
            className="max-w-sm"
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor={segredoCampo}>Chave secreta</Label>
          <Input
            id={segredoCampo}
            type="password"
            autoComplete="off"
            spellCheck={false}
            value={segredo}
            onChange={(e) => setSegredo(e.target.value)}
            className="max-w-sm"
          />
        </div>
        <Button type="submit" disabled={vazio || estado === "salvando"}>
          {estado === "salvando" ? "Salvando…" : "Salvar chave do Google"}
        </Button>
        {estado === "salvo" && (
          <p role="status" className="text-sm text-muted-foreground">
            Chave do Google salva.
          </p>
        )}
        {typeof estado === "object" && (
          <p role="alert" className="text-sm text-destructive">
            {erroAoSalvar(estado.erro)}
          </p>
        )}
      </form>
    </li>
  );
}
