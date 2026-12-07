export function PrivacidadPage() {
  return (
    <div className="card">
      <h1>Aviso de privacidad</h1>
      <p className="muted">
        En RentCar aplicamos la Ley Orgánica de Protección de Datos Personales del Ecuador y solicitamos únicamente la información indispensable para operar tus reservas.
      </p>

      <h2>Qué datos pedimos</h2>
      <p>
        Solicitamos únicamente tu nombre de usuario, correo electrónico opcional, contraseña cifrada y los datos de tu reserva (vehículo y fechas). Nunca solicitamos tu número de cédula ni datos bancarios reales.
      </p>

      <h2>Para qué los usamos</h2>
      <p>
        Utilizamos tus datos exclusivamente para gestionar tu cuenta, procesar tus reservas de vehículos, enviarte avisos en tiempo real sobre el estado de tus solicitudes y aplicar cupones promocionales.
      </p>

      <h2>Quién los ve</h2>
      <p>
        Tus reservas solo son visibles para ti y para el personal autorizado de RentCar (rol agente) encargado de confirmar y entregar los vehículos. No vendemos ni cedemos tus datos a terceros.
      </p>

      <h2>Analítica</h2>
      <p>
        Este sitio utiliza una analítica web de terceros (Cloudflare Web Analytics, sin cookies) para medir visitas agregadas y el origen de llegada desde redes sociales, sin identificarte personalmente.
      </p>

      <h2>Inteligencia artificial</h2>
      <p>
        Cuando utilizas el asistente para interpretar una frase de reserva, únicamente el texto que escribes en ese campo y el catálogo público de vehículos pasan por un proveedor externo de inteligencia artificial (Google Gemini o Groq). En su nivel gratuito, el proveedor puede utilizar esos textos para mejorar sus servicios; no incluimos tu nombre ni tu correo en esa llamada.
      </p>

      <h2>Contacto</h2>
      <p>
        Al registrarte puedes elegir de forma totalmente opcional si aceptas ser contactado para una pregunta breve sobre tu experiencia. Si deseas actualizar o eliminar tus datos, escríbenos a soporte@rentcar-uleam.example.
      </p>
    </div>
  );
}
