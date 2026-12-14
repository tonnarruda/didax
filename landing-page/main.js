(function () {
  'use strict';

  var config = window.DIDAX_CONFIG || {};
  document.getElementById('ano').textContent = String(new Date().getFullYear());

  // ---------- Menu recolhido (abaixo de 1000px) ----------
  var toggle = document.querySelector('.menu-toggle');
  var menu = document.getElementById('menu');
  function setMenu(open) {
    toggle.setAttribute('aria-expanded', String(open));
    toggle.setAttribute('aria-label', open ? 'Fechar menu' : 'Abrir menu');
    menu.classList.toggle('is-open', open);
  }
  if (toggle && menu) {
    toggle.addEventListener('click', function () {
      setMenu(toggle.getAttribute('aria-expanded') !== 'true');
    });
    // Tocar num link leva à seção e fecha o menu.
    menu.addEventListener('click', function (e) {
      if (e.target.closest('a')) setMenu(false);
    });
    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape' && menu.classList.contains('is-open')) {
        setMenu(false);
        toggle.focus();
      }
    });
    // Voltou para a largura do menu completo: não deixa o painel aberto escondido.
    window.matchMedia('(min-width: 1001px)').addEventListener('change', function (e) {
      if (e.matches) setMenu(false);
    });
  }

  // Links ainda sem destino (política, termos) não levam ao topo da página.
  document.querySelectorAll('[data-todo]').forEach(function (link) {
    link.addEventListener('click', function (e) {
      e.preventDefault();
    });
  });

  // ---------- Formulários ----------
  function utmParams() {
    var out = {};
    new URLSearchParams(window.location.search).forEach(function (value, key) {
      if (key.indexOf('utm_') === 0) out[key] = value;
    });
    return out;
  }

  function setStatus(form, text, kind) {
    var el = form.querySelector('.form-status');
    el.textContent = text;
    el.className = 'form-status' + (kind ? ' ' + kind : '');
  }

  function validate(form) {
    var firstInvalid = null;
    form.querySelectorAll('input, select, textarea').forEach(function (field) {
      if (field.classList.contains('hp')) return;
      // Campo só com espaços conta como vazio: antes passava no required e a
      // API recusava com uma mensagem que apontava para o e-mail (L4).
      if (field.required && field.type !== 'checkbox' && !field.value.trim()) field.value = '';
      var ok = field.checkValidity();
      field.setAttribute('aria-invalid', String(!ok));
      if (!ok && !firstInvalid) firstInvalid = field;
    });
    if (firstInvalid) {
      firstInvalid.focus();
      var msg =
        firstInvalid.type === 'email' && firstInvalid.value
          ? 'Confira o e-mail informado.'
          : firstInvalid.type === 'tel' && firstInvalid.value
            ? 'Confira o WhatsApp: use DDD e número, como (11) 90000-0000.'
            : 'Preencha os campos destacados.';
      return msg;
    }
    return null;
  }

  document.querySelectorAll('.lead-form').forEach(function (form) {
    form.addEventListener('input', function (e) {
      if (e.target.getAttribute('aria-invalid') === 'true' && e.target.checkValidity()) {
        e.target.setAttribute('aria-invalid', 'false');
      }
    });

    form.addEventListener('submit', function (e) {
      e.preventDefault();

      var error = validate(form);
      if (error) {
        setStatus(form, error, 'error');
        return;
      }

      var data = new FormData(form);
      // Honeypot: robô preencheu o campo escondido. Finge sucesso e descarta.
      if (data.get('site')) {
        setStatus(form, 'Recebemos seus dados. Obrigado!', 'ok');
        form.reset();
        return;
      }

      if (!config.LEADS_ENDPOINT) {
        setStatus(
          form,
          'O envio ainda não está ativo. Seus dados não foram enviados.',
          'error'
        );
        if (window.console) console.warn('[didax] LEADS_ENDPOINT vazio em config.js');
        return;
      }

      var payload = { tipo: form.getAttribute('data-kind') };
      data.forEach(function (value, key) {
        if (key !== 'site') payload[key] = String(value).trim();
      });
      payload.pagina = window.location.href;
      payload.enviado_em = new Date().toISOString();
      Object.assign(payload, utmParams());

      var button = form.querySelector('button[type="submit"]');
      button.disabled = true;
      setStatus(form, 'Enviando…', '');

      fetch(config.LEADS_ENDPOINT, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify(payload),
      })
        .then(function (res) {
          if (res.status === 503) {
            setStatus(form, 'O envio ainda não está ativo. Seus dados não foram enviados.', 'error');
            return;
          }
          if (res.status === 422) {
            // A API recusou algum campo: é dado a corrigir, não falha de rede.
            setStatus(form, 'Confira os dados informados: e-mail e WhatsApp com DDD.', 'error');
            return;
          }
          if (!res.ok) throw new Error('HTTP ' + res.status);
          form.reset();
          setStatus(
            form,
            'Recebemos seu contato! O nosso time vai falar com você em breve.',
            'ok'
          );
        })
        .catch(function () {
          setStatus(form, 'Não conseguimos enviar agora. Tente de novo em instantes.', 'error');
        })
        .finally(function () {
          button.disabled = false;
        });
    });
  });
})();
