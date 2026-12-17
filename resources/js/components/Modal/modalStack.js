// Відкриті модалки, від нижньої до верхньої. Esc і Tab обробляє лише верхня:
// підтвердження поверх діалогу картки не повинно закривати обидва. Інші
// слухачі Esc (мобільне меню) питають isModalOpen() і поступаються модалці.
const stack = []

// Прокрутку сторінки запамʼятовуємо один раз — коли відкривається перша
// модалка, і повертаємо, коли закривається остання. Якби кожна модалка
// зберігала своє значення, то вкладена запамʼятала б уже `hidden`, і при
// одночасному закритті обох (React прибирає зовнішню першою) сторінка
// лишилась би без прокрутки.
let savedOverflow = ''

export function pushModal(id) {
  if (stack.length === 0) {
    savedOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
  }

  stack.push(id)
}

export function removeModal(id) {
  const index = stack.indexOf(id)

  if (index >= 0) {
    stack.splice(index, 1)
  }

  if (stack.length === 0) {
    document.body.style.overflow = savedOverflow
  }
}

export function isTopModal(id) {
  return stack[stack.length - 1] === id
}

export function isModalOpen() {
  return stack.length > 0
}
