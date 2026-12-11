import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCriarPasta } from "../api/biblioteca";
import { mensagemDaBiblioteca } from "../formatacao-da-biblioteca";

interface Props {
  rotulo: string;
  // sem paiId, a pasta nasce na raiz
  paiId?: string;
  aoCriar: (id: string) => void;
}

// criada, o campo limpa e a chave troca para a próxima
function useNovaPasta({ paiId, aoCriar }: Omit<Props, "rotulo">) {
  const criar = useCriarPasta();
  const [nome, setNome] = useState("");
  const [chave, setChave] = useState(() => crypto.randomUUID());
  const pode = nome.trim() !== "" && !criar.isPending;
  const enviar = () => {
    const aoTerminar = (pasta: { id: string }) => {
      setNome("");
      setChave(crypto.randomUUID());
      aoCriar(pasta.id);
    };
    if (pode)
      criar.mutate(
        { nome: nome.trim(), paiId, chave },
        { onSuccess: aoTerminar },
      );
  };
  return { criar, nome, setNome, pode, enviar };
}

export function NovaPasta({ rotulo, ...props }: Props) {
  const { criar, nome, setNome, pode, enviar } = useNovaPasta(props);
  return (
    <form
      className="space-y-1"
      onSubmit={(evento) => {
        evento.preventDefault();
        enviar();
      }}
    >
      <div className="flex gap-2">
        <Input
          aria-label={`Nome da ${rotulo.toLowerCase()}`}
          maxLength={120}
          placeholder={rotulo}
          value={nome}
          onChange={(e) => setNome(e.target.value)}
        />
        <Button type="submit" variante="contorno" disabled={!pode}>
          Criar pasta
        </Button>
      </div>
      {criar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDaBiblioteca(
            criar.error,
            "criar a pasta",
            "Já existe uma pasta com esse nome aqui.",
          )}
        </p>
      )}
    </form>
  );
}
