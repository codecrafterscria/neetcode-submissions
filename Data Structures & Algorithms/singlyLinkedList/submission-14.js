class LinkedList {
    constructor() {
        this.head = new Node(-1)
        this.tail = this.head
    }

    /**
     * @param {number} index
     * @return {number}
     */
    get(index) {
        let current = this.head.next
        let i = 0
        while(current) {
            if (i == index) {
                return current.getValue()
            }
            current = current.getNext()
            i++
        }
        return -1
    }

    /**
     * @param {number} val
     * @return {void}
     */
    insertHead(val) {
        let newNode = new Node(val)
        newNode.setNext(this.head.getNext())
        this.head.setNext(newNode) 
        if (!newNode.getNext()) {
            this.tail = newNode
        }
    }

    /**
     * @param {number} val
     * @return {void}
     */
    insertTail(val) {
        this.tail.setNext(new Node(val))
        this.tail = this.tail.getNext()
    }

    /**
     * @param {number} index
     * @return {boolean}
     */
    remove(index) {
        let i = 0
        let current = this.head
        while(i < index && current) {
            i++
            current = current.getNext()
        }

        if (current && current.getNext()) {
            if (current.getNext() == this.tail) {
                this.tail = current
            }
            current.setNext(current.getNext().getNext())
            return true
        }
        return false
    }

    /**
     * @return {number[]}
     */
    getValues() {
        const values = []
        let current = this.head.getNext()
        while (current) {
            values.push(current.getValue())
            current = current.getNext()
        }
        return values
    }
}

class Node {
    constructor(value) {
        this.value = value
    }
    setNext(next) {
        this.next = next
    }
    getNext() {
        return this.next
    }
    getValue() {
        return this.value
    }
}
