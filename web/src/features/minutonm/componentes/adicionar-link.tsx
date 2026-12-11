import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useBaixarLink } from "../api/arquivos";
import { detalheDoErro } from "../api/problema";
import { useChaveDoPedido } from "./chave-do-pedido";
import { FormularioDeOrigem } from "./formulario-de-origem";

// 422: o servidor diz por que não baixou (privado, inacessível, grande demais, sem texto, tipo)
function avisoDoErro(erro: unknown): string {
  if (ehStatus(erro, 422))
    return detalheDoErro(erro) ?? "Não foi possível baixar este link.";
  if (ehStatus(erro, 429))
    return "Muitos links seguidos. Espere um minuto e tente de novo.";
  return "Não foi possível baixar o link. Confira a conexão e tente de novo.";
}

interface Props {
  contatoId: string;
  aoTerminar: () => void;
}

// página ou PDF público: o servidor baixa na hora e põe como documento do processo
export function AdicionarLink({ contatoId, aoTerminar }: Props) {
  const baixar = useBaixarLink(contatoId);
  const { chaveDe, aoResponder } = useChaveDoPedido();
  const [url, setUrl] = useState("");
  const endereco = url.trim();
  return (
    <FormularioDeOrigem
      rotulo="Adicionar link"
      aviso={baixar.isError ? avisoDoErro(baixar.error) : null}
      enviando={baixar.isPending}
      podeEnviar={endereco !== ""}
      acao={{ rotulo: "Baixar link", enviando: "Baixando…" }}
      aoEnviar={() =>
        baixar.mutate(
          { url: endereco, chaveIdempotencia: chaveDe(endereco) },
          aoResponder(aoTerminar),
        )
      }
      aoCancelar={aoTerminar}
    >
      <div className="space-y-1">
        <Label htmlFor="link-endereco">Endereço</Label>
        <Input
          id="link-endereco"
          type="url"
          inputMode="url"
          maxLength={2048}
          placeholder="https://"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
        />
      </div>
    </FormularioDeOrigem>
  );
}
