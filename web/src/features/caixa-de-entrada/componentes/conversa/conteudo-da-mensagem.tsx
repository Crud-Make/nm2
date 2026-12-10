import type { Mensagem } from "@/api/tipos";

import { conteudoDaMensagem } from "../../regras/conteudo";
import { MidiaDaMensagem } from "../midia/midia-da-mensagem";

function Legenda({ texto }: { texto: string }) {
  return <p className="mt-1 break-words whitespace-pre-wrap">{texto}</p>;
}

export function ConteudoDaMensagem({ mensagem }: { mensagem: Mensagem }) {
  const conteudo = conteudoDaMensagem(mensagem);
  if (conteudo.tipo === "apagada") {
    return (
      <p className="text-muted-foreground italic">
        Mensagem apagada pelo cliente
      </p>
    );
  }
  if (conteudo.tipo === "texto") {
    return <p className="break-words whitespace-pre-wrap">{conteudo.texto}</p>;
  }
  if (conteudo.tipo === "midia") {
    return (
      <>
        <MidiaDaMensagem
          mensagem={mensagem}
          tipo={conteudo.tipoDeMidia}
          midia={conteudo.midia}
          legenda={conteudo.legenda}
        />
        {conteudo.legenda !== undefined && <Legenda texto={conteudo.legenda} />}
      </>
    );
  }
  return (
    <p className="break-words whitespace-pre-wrap">
      <span className="text-muted-foreground">[{conteudo.rotulo}]</span>
      {conteudo.legenda !== undefined && ` ${conteudo.legenda}`}
    </p>
  );
}
