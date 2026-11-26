#pragma once
#include <string>
using namespace std;
struct FNode { string key; FNode* next; };
struct SinglyLinkedList { FNode* head = nullptr; FNode* tail = nullptr; int size = 0; };
SinglyLinkedList* createSList();
void deleteSList(SinglyLinkedList* list);
void FPUSH_HEAD(SinglyLinkedList* list, const string& key);
void FPUSH_TAIL(SinglyLinkedList* list, const string& key);
bool FPUSH_BEFORE(SinglyLinkedList* list, const string& target, const string& key);
bool FPUSH_AFTER(SinglyLinkedList* list, const string& target, const string& key);
string FPOP_HEAD(SinglyLinkedList* list);
string FPOP_TAIL(SinglyLinkedList* list);
string FPOP_BEFORE(SinglyLinkedList* list, const string& target);
string FPOP_AFTER(SinglyLinkedList* list, const string& target);
bool FGET(SinglyLinkedList* list, const string& key);
void FDEL(SinglyLinkedList* list, const string& key);
string FPRINT_ITER(SinglyLinkedList* list);
string FPRINT_REC(FNode* node);
string FPRINT_REV_REC(FNode* node);
