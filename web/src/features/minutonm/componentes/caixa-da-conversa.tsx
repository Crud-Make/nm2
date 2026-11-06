import { useState } from "react";

import { ehStatus, ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";

import { useEnviarMensagem, useRecarregarConversa } from "../api/conversa";

const novaChave = () => crypto.randomUUID();

// 409: a resposta anterior ainda está sendo escrita ou a conversa foi descartada em outra tela
function avisoDoErro(erro: unknown): string {
  if (ehStatus(erro, 409)) {
    return "A resposta anterior ainda está sendo escrita ou a conversa foi descartada. Recarregamos a conversa.";
  }
  if (ehStatus(erro, 422))
    return "Conversa cheia (200 mensagens). Gere a minuta com esta conversa.";
  if (ehStatus(erro, 429)) return "Muitas mensagens seguidas. Espere um minuto e mande de novo.";
  return "Não foi possível mandar a mensagem. Confira a conexão e mande de novo.";
}

// a chave vale para uma mensagem: repetir após queda de conexão reusa; resposta do servidor troca
export function useMandarMensagem(minutaId: string) {
  const enviar = useEnviarMensagem(minutaId);
  const recarregar = useRecarregarConversa(minutaId);
  const [chave, setChave] = useState(novaChave);
  const [aviso, setAviso] = useState<string | null>(null);
  const mandar = (texto: string, aoMandar?: () => void) => {
    setAviso(null);
    enviar.mutate(
      { texto, chaveIdempotencia: chave },
      {
        onSuccess: () => {
          setChave(novaChave());
          aoMandar?.();
        },
        onError: (erro) => {
          if (erro instanceof ErroDaApi) setChave(novaChave());
          if (ehStatus(erro, 409)) void recarregar();
          setAviso(avisoDoErro(erro));
        },
      },
    );
  };
  return { mandar, mandando: enviar.isPending, aviso };
}

interface Props {
  respondendo: boolean;
  mandando: boolean;
  aviso: string | null;
  aoMandar: (texto: string, aoMandar: () => void) => void;
}

// uma resposta por vez: enquanto escreve, a caixa espera
export function CaixaDaConversa({ respondendo, mandando, aviso, aoMandar }: Props) {
  const [texto, setTexto] = useState("");
  const pode = texto.trim() !== "" && !respondendo && !mandando;
  return (
    <form
      className="space-y-2"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (pode) aoMandar(texto.trim(), () => setTexto(""));
      }}
    >
      <label htmlFor="mensagem-da-conversa" className="sr-only">
        Mensagem
      </label>
      <textarea
        id="mensagem-da-conversa"
        maxLength={4000}
        rows={3}
        placeholder="Pergunte sobre o caso, os documentos ou o modelo"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      {aviso !== null && (
        <p role="alert" className="text-sm text-destructive">
          {aviso}
        </p>
      )}
      <div className="flex items-center justify-end gap-3">
        {respondendo && (
          <span className="text-sm text-muted-foreground">Espere a resposta para mandar outra</span>
        )}
        <Button type="submit" disabled={!pode}>
          {mandando ? "Mandando…" : "Mandar mensagem"}
        </Button>
      </div>
    </form>
  );
}
