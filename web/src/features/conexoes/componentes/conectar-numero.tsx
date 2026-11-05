import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useConectarNumero, type PedidoDoNumero } from "../api/conexoes";

function motivo(erro: unknown): string {
  if (ehStatus(erro, 409)) return "Este número já está conectado.";
  if (ehStatus(erro, 422)) return "A Meta recusou o token ou o número não é desta conta.";
  if (ehStatus(erro, 503)) return "A Meta não respondeu. Tente de novo em instantes.";
  return "Não foi possível conectar o número. Tente de novo.";
}

function Campo(p: {
  id: string;
  rotulo: string;
  valor: string;
  aoMudar: (v: string) => void;
  senha?: boolean;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor={p.id}>{p.rotulo}</Label>
      <Input
        id={p.id}
        type={p.senha === true ? "password" : "text"}
        inputMode={p.senha === true ? undefined : "numeric"}
        autoComplete="off"
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value.trim())}
      />
    </div>
  );
}

// o caminho e o verify token do webhook aparecem uma vez só: o servidor não guarda em claro
function Conectado(p: { numero: string; caminho: string; verify: string; aoFechar: () => void }) {
  return (
    <div role="status" className="space-y-2 text-sm">
      <p className="font-medium">Número {p.numero === "" ? "" : `${p.numero} `}conectado.</p>
      <p className="text-muted-foreground">
        Configure o webhook no app da Meta agora. Estes dados não aparecem de novo.
      </p>
      <dl className="grid gap-1 rounded-md border p-3 font-mono text-xs">
        <dt className="text-muted-foreground">URL de retorno</dt>
        <dd className="break-all">{window.location.origin + p.caminho}</dd>
        <dt className="text-muted-foreground">Verify token</dt>
        <dd className="break-all">{p.verify}</dd>
      </dl>
      <Button variante="contorno" onClick={p.aoFechar}>
        Já configurei
      </Button>
    </div>
  );
}

export function ConectarNumero({ aoFechar }: { aoFechar: () => void }) {
  const conexao = useConectarNumero();
  if (conexao.isSuccess) {
    const d = conexao.data;
    return (
      <Conectado
        numero={d.numeroExibido}
        caminho={d.webhookCaminho}
        verify={d.verifyToken}
        aoFechar={aoFechar}
      />
    );
  }
  return (
    <Formulario
      enviando={conexao.isPending}
      erro={conexao.isError ? motivo(conexao.error) : undefined}
      aoEnviar={(pedido) => conexao.mutate(pedido)}
      aoFechar={aoFechar}
    />
  );
}

function Formulario(p: {
  enviando: boolean;
  erro?: string;
  aoEnviar: (pedido: PedidoDoNumero) => void;
  aoFechar: () => void;
}) {
  const [wabaId, setWaba] = useState("");
  const [phoneNumberId, setNumero] = useState("");
  const [token, setToken] = useState("");
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    p.aoEnviar({ wabaId, phoneNumberId, token });
  }
  const completo = wabaId !== "" && phoneNumberId !== "" && token !== "";
  return (
    <form onSubmit={salvar} className="space-y-3">
      <Campo
        id="numero-waba"
        rotulo="ID da conta WhatsApp Business"
        valor={wabaId}
        aoMudar={setWaba}
      />
      <Campo id="numero-id" rotulo="ID do número" valor={phoneNumberId} aoMudar={setNumero} />
      <Campo id="numero-token" rotulo="Token de sistema" valor={token} aoMudar={setToken} senha />
      {p.erro !== undefined && (
        <p role="alert" className="text-sm text-atencao">
          {p.erro}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={!completo || p.enviando}>
          {p.enviando ? "Conferindo na Meta…" : "Conectar"}
        </Button>
        <Button variante="fantasma" onClick={p.aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}
