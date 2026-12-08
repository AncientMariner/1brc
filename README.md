Input: A text file containing temperature values for a range of weather stations. Each row is one measurement in the format <string: station name>;<float: measurement>.

Output: For each unique station, find the minimum, average and maximum temperature recorded and emit the final result on STDOUT in station name’s alphabetical order with the format {<station name>:<min>/<average>/<max>;<station name>:<min>/<average>/<max>}. Known constrains we are working with:

the temperature value is within [-99.9, 99.9] range.
the temperature value only has exactly one fractional digit.
the byte length of station name is within [1,100] range.
there will be a maximum of 10,000 unique station names.
rounding of temperature values must be done using the semantics of IEEE 754 rounding-direction “roundTowardPositive”.
