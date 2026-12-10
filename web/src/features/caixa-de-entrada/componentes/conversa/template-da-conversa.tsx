import { EnvioDeTemplate } from "./envio-de-template";
import { useEnvioDaConversa } from "./use-envio-da-conversa";

interface Props {
  conversaId: string;
  autorNome: string;
  aoFechar: () => void;
}

// o mesmo envio de template da caixa, para quem está fora dela (spec 036, item 27)
export function TemplateDaConversa({ conversaId, autorNome, aoFechar }: Props) {
  const envio = useEnvioDaConversa(conversaId, autorNome, false);
  return (
    <EnvioDeTemplate
      bloqueado={false}
      enviar={envio.enviar}
      aoFechar={aoFechar}
    />
  );
}
