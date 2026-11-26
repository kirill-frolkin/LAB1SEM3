#include "DoubleLinkedList.h"
using namespace std;
DoublyLinkedList* createDList() { return new DoublyLinkedList; }
void deleteDList(DoublyLinkedList* list) {
    if (!list) return;
    LNode* curr = list->head;
    while(curr) { LNode* next = curr->next; delete curr; curr = next; }
    delete list;
}
void LPUSH_HEAD(DoublyLinkedList* list, const string& key) {
    LNode* newNode = new LNode{key, nullptr, list->head};
    if (list->head) list->head->prev = newNode;
    else list->tail = newNode;
    list->head = newNode;
    list->size++;
}
void LPUSH_TAIL(DoublyLinkedList* list, const string& key) {
    LNode* newNode = new LNode{key, list->tail, nullptr};
    if (list->tail) list->tail->next = newNode;
    else list->head = newNode;
    list->tail = newNode;
    list->size++;
}
bool LPUSH_BEFORE(DoublyLinkedList* list, const string& target, const string& key) {
    if (!list || !list->head) return false;
    LNode* curr = list->head;
    while (curr && curr->key != target) curr = curr->next;
    if (!curr) return false;
    if (curr == list->head) {
        LPUSH_HEAD(list, key);
        return true;
    }
    LNode* newNode = new LNode{key, curr->prev, curr};
    curr->prev->next = newNode;
    curr->prev = newNode;
    list->size++;
    return true;
}
bool LPUSH_AFTER(DoublyLinkedList* list, const string& target, const string& key) {
    if (!list || !list->head) return false;
    LNode* curr = list->head;
    while (curr && curr->key != target) curr = curr->next;
    if (!curr) return false;
    if (curr == list->tail) {
        LPUSH_TAIL(list, key);
        return true;
    }
    LNode* newNode = new LNode{key, curr, curr->next};
    curr->next->prev = newNode;
    curr->next = newNode;
    list->size++;
    return true;
}
string LPOP_HEAD(DoublyLinkedList* list) {
    if (!list || !list->head) return "";
    LNode* temp = list->head;
    string val = temp->key;
    list->head = list->head->next;
    if (list->head) list->head->prev = nullptr;
    else list->tail = nullptr;
    delete temp;
    list->size--;
    return val;
}
string LPOP_TAIL(DoublyLinkedList* list) {
    if (!list || !list->tail) return "";
    LNode* temp = list->tail;
    string val = temp->key;
    list->tail = list->tail->prev;
    if (list->tail) list->tail->next = nullptr;
    else list->head = nullptr;
    delete temp;
    list->size--;
    return val;
}
string LPOP_BEFORE(DoublyLinkedList* list, const string& target) {
    if (!list || !list->head) return "";
    LNode* curr = list->head;
    while (curr && curr->key != target) curr = curr->next;
    if (!curr || !curr->prev) return "";
    if (curr->prev == list->head) return LPOP_HEAD(list);
    LNode* temp = curr->prev;
    string val = temp->key;
    temp->prev->next = curr;
    curr->prev = temp->prev;
    delete temp;
    list->size--;
    return val;
}
string LPOP_AFTER(DoublyLinkedList* list, const string& target) {
    if (!list || !list->head) return "";
    LNode* curr = list->head;
    while (curr && curr->key != target) curr = curr->next;
    if (!curr || !curr->next) return "";
    if (curr->next == list->tail) return LPOP_TAIL(list);
    LNode* temp = curr->next;
    string val = temp->key;
    curr->next = temp->next;
    temp->next->prev = curr;
    delete temp;
    list->size--;
    return val;
}
bool LGET(DoublyLinkedList* list, const string& key) {
    LNode* curr = list->head;
    while(curr) { if (curr->key == key) return true; curr = curr->next; }
    return false;
}
void LDEL(DoublyLinkedList* list, const string& key) {
    LNode* curr = list->head;
    while(curr) {
        if (curr->key == key) {
            if (curr->prev) curr->prev->next = curr->next;
            else list->head = curr->next;
            if (curr->next) curr->next->prev = curr->prev;
            else list->tail = curr->prev;
            delete curr;
            list->size--;
            return;
        }
        curr = curr->next;
    }
}
string LPRINT_FORWARD(DoublyLinkedList* list) {
    if (!list || !list->head) return "";
    string res;
    LNode* curr = list->head;
    while (curr) {
        if (!res.empty()) res += " ";
        res += curr->key;
        curr = curr->next;
    }
    return res;
}
string LPRINT_BACKWARD(DoublyLinkedList* list) {
    if (!list || !list->tail) return "";
    string res;
    LNode* curr = list->tail;
    while (curr) {
        if (!res.empty()) res += " ";
        res += curr->key;
        curr = curr->prev;
    }
    return res;
}
string LPRINT_REC(LNode* node) {
    if (!node) return "";
    if (!node->next) return node->key;
    return node->key + " " + LPRINT_REC(node->next);
}
