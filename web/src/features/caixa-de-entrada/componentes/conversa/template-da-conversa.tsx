import { useState } from "react";

import { Button } from "@/ui/button";

import { useDescartarEnvio, useEnviar, type Envio } from "../../api/envio";
import { motivo } from "../../regras/otimista";
import { EnvioDeTemplate } from "./envio-de-template";
import type { Pedido } from "./use-envio-da-conversa";

interface Props {
  conversaId: string;
  autorNome: string;
  aoFechar: () => void;
}

interface Andamento {
  envio: Envio;
  fase: "enviando" | "enviado" | "falhou";
  erro?: string;
}

// o mesmo envio de template da caixa, para quem está fora dela (spec 036, item 27). Fora da caixa não há
// histórico para mostrar o balão: o resultado aparece aqui
export function TemplateDaConversa({ conversaId, autorNome, aoFechar }: Props) {
  const mutar = useEnviar(conversaId);
  const descartar = useDescartarEnvio();
  const [andamento, setAndamento] = useState<Andamento>();
  function mandar(envio: Envio) {
    setAndamento({ envio, fase: "enviando" });
    mutar(envio, {
      onSuccess: (m) =>
        setAndamento({ envio, fase: m.status === "falhou" ? "falhou" : "enviado", erro: m.erro }),
      onError: (erro) => setAndamento({ envio, fase: "falhou", erro: motivo(erro) }),
    });
  }
  if (andamento === undefined) {
    return (
      <EnvioDeTemplate
        bloqueado={false}
        enviar={(pedido: Pedido) =>
          mandar({ ...pedido, conversaId, autorNome, chave: crypto.randomUUID() })
        }
        aoEnviado={() => {}}
        aoFechar={aoFechar}
      />
    );
  }
  const { envio, fase, erro } = andamento;
  if (fase === "enviando") {
    return (
      <p role="status" className="text-xs text-texto-2">
        Enviando template…
      </p>
    );
  }
  return (
    <div className="flex flex-wrap items-center gap-2 text-xs">
      {fase === "enviado" ? (
        <p role="status" className="text-texto-2">
          Template enviado.
        </p>
      ) : (
        <>
          <p role="alert" className="text-destructive">
            Não enviado{erro === undefined ? "" : `: ${erro}`}
          </p>
          <Button
            className="h-8"
            onClick={() => {
              descartar(envio); // a mesma chave: a Meta não recebe duas vezes
              mandar(envio);
            }}
          >
            Tentar de novo
          </Button>
        </>
      )}
      <Button variante="fantasma" className="h-8" onClick={aoFechar}>
        Fechar
      </Button>
    </div>
  );
}
