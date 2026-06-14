import hljs from 'highlight.js'

class Character {
  characterRaw: string
  index: number
  input: string | null
  extra: boolean

  constructor(character: string, index: number, extra = false) {
    this.characterRaw = character
    this.index = index
    this.input = null
    this.extra = extra
  }

  finished() {
    return this.input != null
  }

  setInput(character: string) {
    this.input = character
  }

  backspace() {
    this.input = null
  }

  correct() {
    return !this.extra && this.input == this.characterRaw
  }
}

class Word {
  wordRaw: string
  index: number
  characters: Array<Character>
  currentCharacter: number
  extraCharacters: Array<Character>
  passToExtraCharacters: boolean
  className: string

  constructor(word: string, index: number, className: string) {
    this.wordRaw = word
    this.index = index
    this.characters = word.split('').map((character, index) => new Character(character, index))
    this.currentCharacter = 0
    this.extraCharacters = []
    this.passToExtraCharacters = false
    this.className = className
  }

  finished() {
    return this.characters.reduce(
      (accumulator, currentCharacter) => accumulator && currentCharacter.finished(),
      true,
    )
  }

  setInput(character: string) {
    // not at extra characters and current character is not max
    if (!this.passToExtraCharacters && this.currentCharacter < this.characters.length) {
      console.debug({
        input: character,
        currentCharacter: this.currentCharacter,
        length: this.characters.length,
      })
      this.characters[this.currentCharacter]?.setInput(character)
      if (this.currentCharacter == this.characters.length - 1) {
        this.passToExtraCharacters = true
        return true
      } else {
        this.currentCharacter++
      }
    } else {
      this.extraCharacters.push(
        new Character(character, this.characters.length + this.extraCharacters.length + 1, true),
      )
    }
  }

  backspace() {
    // If current character is the first character in the word
    if (this.currentCharacter == 0) {
      return true
    } else if (this.extraCharacters.length == 0) {
      if (this.passToExtraCharacters) {
        this.characters[this.currentCharacter]?.backspace()
        this.passToExtraCharacters = false
      } else {
        this.characters[this.currentCharacter - 1]?.backspace()
        this.currentCharacter--
      }
    } else {
      this.extraCharacters.pop()
    }
  }

  correct() {
    return this.characters.reduce(
      (accumulator, currentCharacter) => accumulator && currentCharacter.correct(),
      true,
    )
  }

  allCharacters() {
    return [...this.characters, ...this.extraCharacters]
  }
}

class Line {
  lineRaw: string
  index: number
  words: Word[]
  currentWord: number

  constructor(line: string, index: number, language: string) {
    this.lineRaw = line
    this.index = index
    console.log(line)
    this.words = []
    try {
      const highlightedLine = hljs.highlight(line, { language: language }).value
      console.log(highlightedLine)
      const parser = new DOMParser()
      const doc = parser.parseFromString('<div>' + highlightedLine + '</div>', 'text/xml')
      console.log(doc)
      doc.childNodes[0]?.childNodes.forEach((node) => {
        console.log(node)
        if (node.nodeName === '#text') {
          console.log(node.textContent)
          node.textContent?.split(' ').forEach((word) => {
            console.log(word)
            this.words.push(new Word(word, this.words.length, 'text-black'))
            console.log(this.words[this.words.length - 1])
            if (word !== ' ') this.words.push(new Word(' ', this.words.length, ''))
          })
          this.words.pop() // remove last space
        } else if (node.nodeName === 'span') {
          console.log(node.textContent)
          node.textContent?.split(' ').forEach((textWord) => {
            // @ts-expect-error - Highlight will create class name
            this.words.push(new Word(textWord, this.words.length, node.className))
            this.words.push(new Word(' ', this.words.length, ''))
          })
          this.words.pop() // remove last space
        } else {
          // @ts-expect-error - Highlight will create class name
          this.words.push(new Word(node.textContent, this.words.length, node.className))
        }
      })
    } catch {
      line.split(' ').forEach((word) => {
        console.log(word)
        this.words.push(new Word(word, this.words.length, 'text-black'))
        console.log(this.words[this.words.length - 1])
        if (word !== ' ') this.words.push(new Word(' ', this.words.length, ''))
      })
      this.words.pop() // remove last space
    }

    this.words = this.words.filter((word) => word.wordRaw != '')
    this.words.push(new Word(' ', this.words.length, ''))
    if (this.words.length == 0) {
      this.words[0] = new Word('\n', 0, '')
    } else {
      this.words[this.words.length - 1] = new Word(
        '\n',
        // @ts-expect-error - List access using length
        this.words[this.words.length - 1].index,
        '',
      )
    }
    this.currentWord = 0
    //this.words.push(new Word(' ', this.words.length, ''))
  }

  finished() {
    return this.words.reduce(
      (accumulator, currentWord) => accumulator && currentWord.finished(),
      true,
    )
  }

  setInput(character: string) {
    // If the current word is a Space or New Line, pass the input to the previous word
    if ([' ', '\n'].includes(this.words[this.currentWord]?.wordRaw ?? '')) {
      this.words[this.currentWord - 1]?.setInput(character)
    } else {
      // Pass the input to the current word
      const goToNextWord = this.words[this.currentWord]?.setInput(character)
      // If the current word is filled, go to next word
      if (goToNextWord) {
        this.currentWord++
      }
    }
  }

  backspace() {
    // Current word is not the first on the line AND is a Space AND the previous word has extra characters
    let previousWord
    if (
      this.currentWord != 0 &&
      this.words[this.currentWord]?.wordRaw == ' ' &&
      // @ts-expect-error - List access using length
      this.words[this.currentWord - 1]?.extraCharacters.length > 0
    ) {
      previousWord = this.words[this.currentWord - 1]?.backspace()
      return false
    }
    // Current word is not the first on the line AND is a Space and the previous word has no extra characters
    else if (
      this.currentWord != 0 &&
      this.words[this.currentWord]?.wordRaw == ' ' &&
      this.words[this.currentWord - 1]?.extraCharacters.length == 0
    ) {
      previousWord = this.words[this.currentWord - 1]?.backspace()
      this.currentWord--
      return false
    } else {
      // Current word is regular
      previousWord = this.words[this.currentWord]?.backspace()

      if (this.currentWord == 0 && previousWord) {
        return true
      } else if (previousWord) {
        this.currentWord--
        return false
      } else {
        return false
      }
    }
  }

  space() {
    // Space should go to the next non-Space word

    // If last word on line
    if (this.currentWord == this.words.length - 1) {
      console.log("'space' on last word on line")
      return
    }

    // If the next word is a Space, go to the next word after that
    if (this.words[this.currentWord]?.wordRaw == ' ') {
      console.log("'space' on space word")
      this.currentWord++
      return
    }

    // If next character is space within current word
    const currentWord = this.words[this.currentWord]
    if (!currentWord) return
    console.log(currentWord.characters[currentWord.currentCharacter]?.characterRaw)
    console.log(currentWord.characters[currentWord.currentCharacter + 1]?.characterRaw)
    if (currentWord.characters[currentWord.currentCharacter]?.characterRaw == ' ') {
      console.log("'space' within a word where next character is a space")
      this.setInput(' ')
      return
    }

    // Go to next word
    this.currentWord++
  }

  tab() {
    // For Tab-Length (4) go to next work if the current word is a Space
    if (this.words[this.currentWord]?.wordRaw == '\t') {
      console.debug('Entered tab on Tab wors')
      this.currentWord++
      return
    }
    for (let i = 0; i < 4; i++) {
      if (this.words[this.currentWord]?.wordRaw == ' ') {
        this.currentWord++
      }
    }
  }

  correct() {
    return this.words.reduce(
      (accumulator, currentWord) => accumulator && currentWord.correct(),
      true,
    )
  }
}

export default class Prompt {
  promptRaw: string
  lines: Line[]
  currentLine: number

  constructor(prompt: string, language: string) {
    this.promptRaw = prompt
    this.lines = prompt
      .replace('\t', '    ')
      .split('\n')
      .map((line, index) => new Line(line, index, language))
    this.currentLine = 0
  }

  finished() {
    return this.lines.reduce(
      (accumulator, currentLine) => accumulator && currentLine.finished(),
      true,
    )
  }

  setInput(character: string) {
    // Pass input to current line
    this.lines[this.currentLine]?.setInput(character)
  }

  backspace() {
    // Pass backspace to current line
    const goToPreviousLine = this.lines[this.currentLine]?.backspace()

    // Go to the previous line if the current line is not the first AND current line has no inputs
    if (this.currentLine != 0 && goToPreviousLine) {
      this.currentLine--
    }
  }

  enter() {
    // Go to next line if it is not the last line
    if (this.currentLine < this.lines.length - 1) {
      this.currentLine++
    }
  }

  space() {
    // Pass space to current line
    this.lines[this.currentLine]?.space()
  }

  tab() {
    // Pass tab to current line
    this.lines[this.currentLine]?.tab()
  }

  correct() {
    return this.lines.reduce(
      (accumulator, currentLine) => accumulator && currentLine.correct(),
      true,
    )
  }

  currentCharacter(lineIndex: number, wordIndex: number, characterIndex: number): boolean {
    const line = this.lines[this.currentLine]
    if (!line) return false
    const word = line.words[line.currentWord]
    if (!word) return false
    let character
    if (word.extraCharacters.length > 0) {
      character = word.extraCharacters[word.extraCharacters.length - 1]
    } else {
      character = word.characters[word.currentCharacter]
    }
    if (!character) return false
    return lineIndex == line.index && wordIndex == word.index && characterIndex == character.index
  }

  passCharacter(lineIndex: number, wordIndex: number, characterIndex: number) {
    const line = this.lines[this.currentLine]
    if (!line) return
    const word = line.words[line.currentWord]
    if (!word) return
    let character
    if (word.extraCharacters.length > 0) {
      character = word.extraCharacters[word.extraCharacters.length - 1]
    } else {
      character = word.characters[word.currentCharacter]
    }
    if (!character) return

    if (lineIndex < line.index) {
      return true
    } else if (lineIndex > line.index) {
      return false
    } else {
      if (wordIndex < word.index) {
        return true
      } else if (wordIndex > word.index) {
        return false
      } else {
        if (characterIndex < character.index) {
          return true
        } else if (characterIndex > character.index) {
          return false
        }
      }
    }
  }

  getPosition(characterNumber: number) {
    let currentCharacterNumber = 0

    this.lines.forEach((line, lineIndex) => {
      line.words.forEach((word, wordIndex) => {
        word.characters.forEach((character, characterIndex) => {
          if (characterNumber == currentCharacterNumber) {
            return [lineIndex, wordIndex, characterIndex]
          }
          currentCharacterNumber += 1
        })
      })
    })
  }

  results() {
    // Words per Minute
    const correctCharacters = this.lines.reduce((accumulatorLine, currentLine) => {
      console.log('Line', currentLine.lineRaw)
      return (
        accumulatorLine +
        currentLine.words.reduce((accumulatorWord, currentWord) => {
          if (currentWord.correct()) {
            console.log('Word', currentWord.wordRaw, currentWord.characters.length)
            return accumulatorWord + currentWord.characters.length
          } else {
            return accumulatorWord + 0
          }
        }, 0)
      )
    }, 0)

    const wpm = (correctCharacters / 5) * 2

    return wpm
  }
}
