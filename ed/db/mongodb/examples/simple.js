db.test.insert({
  name: 'test_1',
  doubl1: Double(12345678901234567890123456789.01),
  doubl2: Double(1.012345678901234567890123456789),
  numberDecimal1: NumberDecimal('12345678901234567890123456789.01'),
  numberDecimal2: NumberDecimal('1.012345678901234567890123456789012'),
  // numberDecimal2: NumberDecimal('1.0123456789012345678901234567890123'), // is not a valid Decimal128 string
  numberDecimal3: NumberDecimal('12345678901234567.01234567890123456'),
  // numberDecimal3: NumberDecimal('12345678901234567.012345678901234567'), // is not a valid Decimal128 string
});

db.test.find({name: 'test_1'});
/*
{
  _id: ObjectId('6afc4bd4becbe3f967ee92db'),
  name: 'test_1',
  doubl1: 1.2345678901234568e+28,
  doubl2: 1.0123456789012346,
  numberDecimal1: Decimal128('12345678901234567890123456789.01'),
  numberDecimal2: Decimal128('1.012345678901234567890123456789012'),
  numberDecimal3: Decimal128('12345678901234567.01234567890123456')
}
*/


db.test.update(
  {name: 'test_1'}, {$inc: {doubl1: 1, doubl2: 1, numberDecimal1: 1, numberDecimal2: 1, numberDecimal3: 1}}
);

db.test.find({name: 'test_1'});
/*
{
  _id: ObjectId('6afc4ee8927f80df8575edd9'),
  name: 'test_1',
  doubl1: 1.2345678901234568e+28,
  doubl2: 2.0123456789012346,
  numberDecimal1: Decimal128('12345678901234567890123456790.01'),
  numberDecimal2: Decimal128('2.012345678901234567890123456789012'),
  numberDecimal3: Decimal128('12345678901234568.01234567890123456')
}
*/

db.test.deleteMany({name: 'test_1'});
